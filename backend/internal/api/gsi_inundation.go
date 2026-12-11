package api

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"path"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"golang.org/x/text/encoding/japanese"
)

const gsiDisasterIndex = "https://www.gsi.go.jp/bousai.html"

// JMA AreaFloodForecast codes and the river coverage of each bulletin.
var arakawaAreaRivers = map[string][]string{
	"830304000100": {"荒川"},
	"830304000300": {"芝川", "新芝川"},
	"830304001200": {"新河岸川"},
	"830304003200": {"石神井川"},
	"830304004400": {"神田川"},
	"830304004700": {"妙正寺川"},
	"830304004900": {"善福寺川"},
	"830304006400": {"入間川", "小畔川", "越辺川", "都幾川", "高麗川"}, // 旧・入間川流域
	"830304006403": {"入間川"},
	"830304007000": {"越辺川", "都幾川", "高麗川"},
	"830304007100": {"入間川", "小畔川"},
}

type gsiCatalog struct {
	client *http.Client
}

func newGSICatalog() gsiCatalog {
	return gsiCatalog{client: &http.Client{
		Timeout: 10 * time.Second,
		CheckRedirect: func(request *http.Request, previous []*http.Request) error {
			if len(previous) >= 3 || !isOfficialGSIURL(request.URL) {
				return http.ErrUseLastResponse
			}
			return nil
		},
	}}
}

func (api *API) hasPendingInundation() bool {
	api.mu.Lock()
	defer api.mu.Unlock()
	for _, d := range api.data.Disasters {
		if d.AssessmentStatus == awaitingInundation && len(arakawaAreaRivers[d.EventID]) > 0 {
			return true
		}
	}
	return false
}

func (catalog gsiCatalog) assessFloods(ctx context.Context, api *API) error {
	floods := api.liveFloodDisasters()
	years := make(map[int]bool)
	for _, d := range floods {
		if d.AssessmentStatus == awaitingInundation && len(arakawaAreaRivers[d.EventID]) > 0 {
			years[d.ObservedAt.In(japanTime).Year()] = true
		}
	}
	if len(years) == 0 {
		return nil
	}
	pages, err := catalog.disasterPages(ctx, years)
	if err != nil {
		return err
	}
	var maps []gsiMap
	for _, page := range pages {
		data, err := getFloodResource(ctx, catalog.client, page.String(), 2<<20)
		if err != nil {
			return err
		}
		pageMaps, err := gsiPageMaps(data, page)
		if err != nil {
			return fmt.Errorf("parse %s: %w", page, err)
		}
		maps = append(maps, pageMaps...)
		historical, err := catalog.historicalArakawaMap(ctx, page, data)
		if err != nil {
			return err
		}
		if historical.download != "" {
			maps = append(maps, historical)
		}
	}

	var errs []error
	for _, d := range floods {
		if d.AssessmentStatus != awaitingInundation {
			continue
		}
		match := findGSIMap(d, floods, maps)
		if match.download == "" {
			continue
		}
		area, err := catalog.downloadArea(ctx, match)
		if err == nil {
			err = api.applyFloodInundation(d.ID, area, match)
		}
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", d.ID, err))
		}
	}
	return errors.Join(errs...)
}

func (catalog gsiCatalog) disasterPages(ctx context.Context, years map[int]bool) ([]*url.URL, error) {
	var pages []*url.URL
	seen := make(map[string]bool)
	for _, endpoint := range []string{gsiDisasterIndex, gsiHistoricalIndex} {
		index, _ := url.Parse(endpoint)
		data, err := getFloodResource(ctx, catalog.client, endpoint, 2<<20)
		if err != nil {
			return nil, err
		}
		found, err := gsiDisasterPages(data, index, years)
		if err != nil {
			return nil, err
		}
		for _, page := range found {
			if !seen[page.String()] {
				seen[page.String()] = true
				pages = append(pages, page)
			}
		}
	}
	return pages, nil
}

func findGSIMap(d disaster, floods []disaster, maps []gsiMap) gsiMap {
	var match gsiMap
	for _, candidate := range maps {
		if !candidate.matchesArea(d) {
			continue
		}
		if candidate.observedAt.IsZero() && candidate.year == d.ObservedAt.In(japanTime).Year() {
			return gsiMap{}
		}
		if candidate.historical != nil && !candidate.historical.confirms(d) {
			continue
		}
		if candidate.historical == nil && !gsiDateMatches(candidate.observedAt, d) {
			continue
		}
		if match.download != "" && (match.download != candidate.download ||
			!match.observedAt.Equal(candidate.observedAt) || match.archiveMember != candidate.archiveMember ||
			!slices.Equal(match.rivers, candidate.rivers)) {
			return gsiMap{}
		}
		match = candidate
	}
	if match.download == "" || match.observedAt.Before(d.ObservedAt) {
		return gsiMap{}
	}
	for _, other := range floods {
		historicalOverlap := match.historical != nil &&
			!other.ObservedAt.After(match.observedAt) &&
			(!other.ObservedAt.Before(match.historical.firstReportAt) ||
				!other.FloodConfirmedThrough.Before(match.historical.firstReportAt))
		if other.ID != d.ID && (other.InundationDownload == match.download ||
			((historicalOverlap || gsiDateMatches(match.observedAt, other)) && match.matchesArea(other))) {
			return gsiMap{}
		}
	}
	for _, candidate := range maps {
		if candidate.download == match.download && (!candidate.observedAt.Equal(match.observedAt) ||
			candidate.prefecture != match.prefecture || candidate.arakawaBasin != match.arakawaBasin ||
			candidate.archiveMember != match.archiveMember || !slices.Equal(candidate.rivers, match.rivers)) {
			return gsiMap{}
		}
	}
	return match
}

func (candidate gsiMap) matchesArea(d disaster) bool {
	if len(candidate.rivers) == 0 || (!candidate.arakawaBasin && candidate.prefecture == "") ||
		(candidate.prefecture != "" && candidate.prefecture != d.Region) {
		return false
	}
	// The Arakawa in Niigata can also be described as 荒川水系 荒川.
	if d.EventID == "830304000100" && candidate.prefecture == "" {
		return false
	}
	known := arakawaAreaRivers[d.EventID]
	for _, river := range candidate.rivers {
		if !slices.Contains(known, river) {
			return false
		}
	}
	return true
}

func sameJapanDay(a, b time.Time) bool {
	year, month, day := a.In(japanTime).Date()
	otherYear, otherMonth, otherDay := b.In(japanTime).Date()
	return year == otherYear && month == otherMonth && day == otherDay
}

func gsiDateMatches(observedAt time.Time, d disaster) bool {
	return sameJapanDay(observedAt, d.ObservedAt) ||
		(!observedAt.Before(d.ObservedAt) && !observedAt.After(d.FloodConfirmedThrough))
}

func (catalog gsiCatalog) downloadArea(ctx context.Context, match gsiMap) (floodArea, error) {
	const sizeLimit = 32 << 20
	link, err := url.Parse(match.download)
	if err != nil || !isOfficialGSIURL(link) {
		return nil, errors.New("invalid GSI download URL")
	}
	data, err := getFloodResource(ctx, catalog.client, match.download, sizeLimit)
	if err != nil {
		return nil, err
	}
	if strings.EqualFold(path.Ext(link.Path), ".zip") {
		archive, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
		if err != nil {
			return nil, err
		}
		var geoJSON *zip.File
		for _, entry := range archive.File {
			if entry.FileInfo().IsDir() || !strings.EqualFold(path.Ext(entry.Name), ".geojson") {
				continue
			}
			name := path.Base(entry.Name)
			if match.archiveMember != "" {
				if !utf8.ValidString(name) {
					name, err = japanese.ShiftJIS.NewDecoder().String(name)
					if err != nil {
						return nil, err
					}
				}
				if name != match.archiveMember {
					continue
				}
			}
			if geoJSON != nil {
				return nil, errors.New("GSI ZIP contains more than one matching GeoJSON")
			}
			geoJSON = entry
		}
		if geoJSON == nil {
			return nil, errors.New("GSI ZIP contains no matching GeoJSON")
		}
		reader, err := geoJSON.Open()
		if err != nil {
			return nil, err
		}
		defer reader.Close()
		data, err = readFloodData(reader, sizeLimit)
		if err != nil {
			return nil, err
		}
	}
	if match.archiveSHA256 != "" && fmt.Sprintf("%x", sha256.Sum256(data)) != match.archiveSHA256 {
		return nil, errors.New("GSI GeoJSON differs from the reviewed archive member")
	}
	return readFloodArea(data)
}
