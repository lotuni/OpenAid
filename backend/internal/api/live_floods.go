package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

const (
	awaitingInundation = "awaiting_inundation"
	floodAssessed      = "assessed"
	floodCancelled     = "cancelled"
)

type floodWatch struct {
	LastIssuedAt  time.Time
	DisasterID    string
	Active        bool
	FloodReportAt time.Time
	FloodSerial   string
}

type receivedFloodReport struct {
	jmaFloodReport
	link string
}

// The JMA EventID identifies a forecast area. The first confirmed bulletin
// gives each flood episode its own identifier even if the area floods again.
func (api *API) registerFloodReport(message receivedFloodReport) error {
	head := message.Head
	area := head.EventID
	if message.Title != floodBulletinTitle || message.Status != "通常" || !arakawaForecastArea(area) {
		return nil
	}
	if head.ReportedAt.IsZero() || message.IssuedAt.IsZero() || head.Serial == "" {
		return errors.New("Arakawa flood bulletin is missing its timestamp or serial")
	}
	kind := message.forecastKind()
	switch head.InfoType {
	case "発表", "訂正":
		if kind == "" || head.Title == "" {
			return errors.New("Arakawa flood bulletin is missing its forecast kind or title")
		}
	case "取消":
	default:
		return nil
	}
	flooding := head.InfoType != "取消" && (kind == "51" || kind == "53")

	api.mu.Lock()
	defer api.mu.Unlock()
	watch := api.data.FloodAreas[area]
	if !message.IssuedAt.After(watch.LastIssuedAt) {
		return nil
	}
	watch.LastIssuedAt = message.IssuedAt
	if head.InfoType == "発表" && head.Serial == "1" && head.ReportedAt.After(watch.FloodReportAt) {
		watch.Active = false
	}
	var update disaster
	switch {
	case flooding:
		if !watch.Active {
			id := "disaster_jma_" + area + "_" + head.ReportedAt.UTC().Format("20060102T150405Z")
			watch.DisasterID = id
			if _, exists := api.data.Disasters[id]; !exists {
				update = disaster{
					ID: id, EventID: area, Name: head.Title, ObservedAt: head.ReportedAt,
					Region: message.forecastRegion(), AssessmentStatus: awaitingInundation,
					BulletinURL: message.link, FloodConfirmedThrough: head.ReportedAt,
				}
			}
		} else if current := api.data.Disasters[watch.DisasterID]; head.ReportedAt.After(current.FloodConfirmedThrough) {
			update = current
			update.FloodConfirmedThrough = head.ReportedAt
		}
		watch.Active = true
		watch.FloodReportAt = head.ReportedAt
		watch.FloodSerial = head.Serial
	case (head.InfoType == "取消" || head.InfoType == "訂正") &&
		watch.FloodSerial == head.Serial && watch.FloodReportAt.Equal(head.ReportedAt):
		current := api.data.Disasters[watch.DisasterID]
		if current.AssessmentStatus == awaitingInundation {
			update = current
			update.AssessmentStatus = floodCancelled
		}
		watch.Active = false
	case (kind == "10" || kind == "20") && head.InfoType == "発表":
		// An all-clear or an initial advisory marks the boundary of a series.
		watch.Active = false
	}

	return api.change(func() {
		if api.data.FloodAreas == nil {
			api.data.FloodAreas = make(map[string]floodWatch)
		}
		api.data.FloodAreas[area] = watch
		if update.ID != "" {
			api.data.Disasters[update.ID] = update
		}
	})
}

func arakawaForecastArea(code string) bool {
	if len(code) != 12 || !strings.HasPrefix(code, "830304") {
		return false
	}
	return strings.Trim(code[6:], "0123456789") == ""
}

func (report jmaFloodReport) forecastRegion() string {
	for _, group := range report.Head.Groups {
		if group.Type != "指定河川洪水予報（府県予報区等）" {
			continue
		}
		for _, item := range group.Items {
			for _, area := range item.Areas {
				if area.Name != "" {
					return area.Name
				}
			}
		}
	}
	return "荒川水系"
}

// JMA and GSI do not publish a shared disaster ID. A local operator pairs
// the official GeoJSON with the specific detected event in this file.
type inundationFile struct {
	DisasterID         string          `json:"disaster_id"`
	ForecastAreaCode   string          `json:"forecast_area_code"`
	BulletinReportedAt time.Time       `json:"bulletin_reported_at"`
	SourceURL          string          `json:"source_url"`
	GeoJSON            json.RawMessage `json:"geojson"`
}

func (api *API) importFloodInundation(directory string) error {
	var pending []disaster
	for _, d := range api.liveFloodDisasters() {
		if d.AssessmentStatus == awaitingInundation {
			pending = append(pending, d)
		}
	}
	slices.SortFunc(pending, func(a, b disaster) int {
		if order := a.ObservedAt.Compare(b.ObservedAt); order != 0 {
			return order
		}
		return strings.Compare(a.ID, b.ID)
	})

	var errs []error
	for _, d := range pending {
		path := filepath.Join(directory, d.ID+".json")
		if err := api.applyInundationFile(d, path); err != nil && !errors.Is(err, os.ErrNotExist) {
			errs = append(errs, fmt.Errorf("inundation for %s: %w", d.ID, err))
		}
	}
	return errors.Join(errs...)
}

func (api *API) liveFloodDisasters() []disaster {
	api.mu.Lock()
	defer api.mu.Unlock()
	var floods []disaster
	for _, d := range api.data.Disasters {
		if d.AssessmentStatus == awaitingInundation || d.AssessmentStatus == floodAssessed {
			floods = append(floods, d)
		}
	}
	return floods
}

func (api *API) applyInundationFile(d disaster, path string) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()
	data, err := readFloodData(file, 32<<20)
	if err != nil {
		return err
	}
	var input inundationFile
	if err := json.Unmarshal(data, &input); err != nil {
		return err
	}
	if input.DisasterID != d.ID || input.ForecastAreaCode != d.EventID || !input.BulletinReportedAt.Equal(d.ObservedAt) {
		return errors.New("disaster ID, forecast area, or report time does not match")
	}
	source, err := url.Parse(input.SourceURL)
	if err != nil || source.Scheme != "https" || source.User != nil ||
		(source.Hostname() != "gsi.go.jp" && !strings.HasSuffix(source.Hostname(), ".gsi.go.jp")) {
		return errors.New("source_url must be an HTTPS URL from GSI")
	}
	area, err := readFloodArea(input.GeoJSON)
	if err != nil {
		return err
	}

	return api.applyFloodInundation(d.ID, area, gsiMap{page: input.SourceURL})
}

func (api *API) applyFloodInundation(id string, area floodArea, source gsiMap) error {
	api.mu.Lock()
	defer api.mu.Unlock()
	current := api.data.Disasters[id]
	if current.AssessmentStatus != awaitingInundation {
		return nil
	}
	current.AssessmentStatus = floodAssessed
	current.InundationSource = source.page
	current.InundationDownload = source.download
	current.InundationObservedAt = source.observedAt
	current.InundationArchiveMember = source.archiveMember
	if source.historical != nil {
		current.InundationEvidence = source.historical.sources
	}
	_, err := api.startFloodSupport(current, area, "project_"+id, "donation_"+id)
	return err
}
