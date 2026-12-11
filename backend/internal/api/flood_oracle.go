package api

import (
	"bytes"
	"compress/gzip"
	_ "embed"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"math"
	"sync"
	"time"
)

//go:embed fixtures/iruma-flood-20191013.xml
var irumaFloodXML []byte

//go:embed fixtures/arakawa-inundation-20191018.geojson.gz
var arakawaInundationGzip []byte

type floodReplay struct {
	bulletin disaster
	area     floodArea
}

var loadDemoFlood = sync.OnceValues(func() (floodReplay, error) {
	bulletin, err := readIrumaFlood(irumaFloodXML)
	if err != nil {
		return floodReplay{}, err
	}
	reader, err := gzip.NewReader(bytes.NewReader(arakawaInundationGzip))
	if err != nil {
		return floodReplay{}, fmt.Errorf("open GSI inundation GeoJSON: %w", err)
	}
	defer reader.Close()
	data, err := io.ReadAll(reader)
	if err != nil {
		return floodReplay{}, fmt.Errorf("read GSI inundation GeoJSON: %w", err)
	}
	area, err := readFloodArea(data)
	return floodReplay{bulletin: bulletin, area: area}, err
})

const floodBulletinTitle = "指定河川洪水予報"

type jmaFloodReport struct {
	XMLName  xml.Name  `xml:"http://xml.kishou.go.jp/jmaxml1/ Report"`
	Title    string    `xml:"Control>Title"`
	Status   string    `xml:"Control>Status"`
	IssuedAt time.Time `xml:"Control>DateTime"`
	Head     struct {
		Title      string    `xml:"Title"`
		ReportedAt time.Time `xml:"ReportDateTime"`
		EventID    string    `xml:"EventID"`
		InfoType   string    `xml:"InfoType"`
		Serial     string    `xml:"Serial"`
		Groups     []struct {
			Type  string `xml:"type,attr"`
			Items []struct {
				Kind  string `xml:"Kind>Code"`
				Areas []struct {
					Code string `xml:"Code"`
					Name string `xml:"Name"`
				} `xml:"Areas>Area"`
			} `xml:"Item"`
		} `xml:"Headline>Information"`
	} `xml:"Head"`
}

func (report jmaFloodReport) forecastKind() string {
	for _, group := range report.Head.Groups {
		if group.Type != "指定河川洪水予報（予報区域）" {
			continue
		}
		for _, item := range group.Items {
			for _, area := range item.Areas {
				if area.Code == report.Head.EventID {
					return item.Kind
				}
			}
		}
	}
	return ""
}

func readIrumaFlood(data []byte) (disaster, error) {
	const forecastArea = "830304006400" // 入間川流域 (2019年当時)
	var report jmaFloodReport
	if err := xml.Unmarshal(data, &report); err != nil {
		return disaster{}, fmt.Errorf("decode JMA flood bulletin: %w", err)
	}
	head := report.Head
	if report.Title != floodBulletinTitle || report.Status != "通常" || head.InfoType != "発表" ||
		head.EventID != forecastArea || head.Title == "" || head.ReportedAt.IsZero() {
		return disaster{}, errors.New("expected a normal JMA flood bulletin for the Iruma basin")
	}
	if report.forecastKind() != "51" {
		return disaster{}, errors.New("JMA bulletin does not report flooding in the Iruma basin")
	}
	return disaster{
		ID: emergencyFloodDisasterID, EventID: head.EventID, Name: head.Title,
		Region: "埼玉県", ObservedAt: head.ReportedAt,
	}, nil
}

type position [2]float64 // GeoJSON longitude, latitude

func (p *position) UnmarshalJSON(data []byte) error {
	var xy [2]*float64
	if err := json.Unmarshal(data, &xy); err != nil {
		return err
	}
	if xy[0] == nil || xy[1] == nil || math.Abs(*xy[0]) > 180 || math.Abs(*xy[1]) > 90 {
		return errors.New("invalid GeoJSON longitude or latitude")
	}
	*p = position{*xy[0], *xy[1]}
	return nil
}

type polygon [][]position
type floodArea [][]polygon // Features, each with one or more polygons.

func readFloodArea(data []byte) (floodArea, error) {
	var collection struct {
		Type     string `json:"type"`
		Features []struct {
			Type     string `json:"type"`
			Geometry struct {
				Type        string          `json:"type"`
				Coordinates json.RawMessage `json:"coordinates"`
			} `json:"geometry"`
		} `json:"features"`
	}
	if err := json.Unmarshal(data, &collection); err != nil {
		return nil, fmt.Errorf("decode GSI inundation GeoJSON: %w", err)
	}
	if collection.Type != "FeatureCollection" || len(collection.Features) == 0 {
		return nil, errors.New("expected an inundation GeoJSON FeatureCollection")
	}
	area := make(floodArea, len(collection.Features))
	for i, feature := range collection.Features {
		if feature.Type != "Feature" {
			return nil, fmt.Errorf("inundation item %d is not a GeoJSON feature", i+1)
		}
		geometry := feature.Geometry
		switch geometry.Type {
		case "Polygon":
			var shape polygon
			if err := json.Unmarshal(geometry.Coordinates, &shape); err != nil {
				return nil, fmt.Errorf("decode inundation polygon in feature %d: %w", i+1, err)
			}
			area[i] = []polygon{shape}
		case "MultiPolygon":
			if err := json.Unmarshal(geometry.Coordinates, &area[i]); err != nil {
				return nil, fmt.Errorf("decode inundation multipolygon in feature %d: %w", i+1, err)
			}
		default:
			return nil, fmt.Errorf("unsupported inundation geometry %q in feature %d", geometry.Type, i+1)
		}
		if len(area[i]) == 0 {
			return nil, fmt.Errorf("empty inundation feature %d", i+1)
		}
		for _, shape := range area[i] {
			if len(shape) == 0 {
				return nil, fmt.Errorf("missing polygon rings in inundation feature %d", i+1)
			}
			for _, ring := range shape {
				if !validRing(ring) {
					return nil, fmt.Errorf("invalid polygon ring in inundation feature %d", i+1)
				}
			}
		}
	}
	return area, nil
}

func validRing(ring []position) bool {
	if len(ring) < 4 || ring[0] != ring[len(ring)-1] {
		return false
	}
	origin := ring[0]
	var area float64
	for i, a := range ring[:len(ring)-1] {
		b := ring[i+1]
		area += (a[0]-origin[0])*(b[1]-origin[1]) - (a[1]-origin[1])*(b[0]-origin[0])
	}
	return area != 0
}

// featureAt returns the one-based index of a feature that strictly contains
// the home. A point on a boundary alone needs review before it can qualify.
func (area floodArea) featureAt(home position) (featureIndex int, boundary bool) {
	for i, feature := range area {
		for _, shape := range feature {
			inside, edge := shape.contains(home)
			if inside {
				return i + 1, false
			}
			boundary = boundary || edge
		}
	}
	return 0, boundary
}

func (shape polygon) contains(home position) (inside, boundary bool) {
	inside, boundary = ringContains(shape[0], home)
	if boundary || !inside {
		return false, boundary
	}
	for _, hole := range shape[1:] {
		insideHole, edge := ringContains(hole, home)
		if edge || insideHole {
			return false, edge
		}
	}
	return true, false
}

func ringContains(ring []position, point position) (inside, boundary bool) {
	x, y := point[0], point[1]
	for i, a := range ring[:len(ring)-1] {
		b := ring[i+1]
		dx, dy := b[0]-a[0], b[1]-a[1]
		if x >= min(a[0], b[0]) && x <= max(a[0], b[0]) &&
			y >= min(a[1], b[1]) && y <= max(a[1], b[1]) &&
			math.Abs((x-a[0])*dy-(y-a[1])*dx) <= 1e-12*(math.Abs(dx)+math.Abs(dy)) {
			return false, true
		}
		if (a[1] > y) != (b[1] > y) && x < a[0]+dx*(y-a[1])/dy {
			inside = !inside
		}
	}
	return inside, false
}
