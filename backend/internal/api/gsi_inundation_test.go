package api

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type gsiTransport func(*http.Request) (*http.Response, error)

func (f gsiTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	return f(request)
}

const (
	testGSIPage = "https://www.gsi.go.jp/BOUSAI/R8_0820_heavyrain.html"
	testGSIData = "https://www1.gsi.go.jp/geowww/saigai/arakawa/inundation.zip"
)

func gsiFixturePage(maps ...[2]string) string {
	var page strings.Builder
	page.WriteString(`<h1>令和8年（2026年）8月20日の大雨に関する情報</h1><h3>1.浸水推定図</h3><div class="base_txt">`)
	for _, m := range maps {
		fmt.Fprintf(&page, `%s<br><img alt="浸水推定図"><br><a href="/common/map.pdf">浸水推定図</a>（PDF:7MB）<br>
<a href="%s">浸水推定図の浸水範囲の輪郭線GeoJSONファイルのダウンロード</a>（ZIP形式）<br><br>`, m[0], m[1])
	}
	page.WriteString("</div>")
	return page.String()
}

func TestGSICatalogOnlyAssessesUnambiguousFlood(t *testing.T) {
	at := time.Date(2026, 8, 19, 16, 10, 0, 0, time.UTC) // 8月20日01時10分 JST
	const match = "大雨による浸水推定図「荒川水系 入間川」　令和8年8月20日2時時点（8月21日公開）"
	const equivalentForecastArea = "830304006403"
	const geometry = `{"type":"FeatureCollection","features":[{"type":"Feature","geometry":{
		"type":"Polygon","coordinates":[[[139.520,35.9438],[139.522,35.9438],[139.522,35.945],
		[139.520,35.945],[139.520,35.9438]]]}}]}`
	for _, test := range []struct {
		name          string
		captions      [][2]string
		competingArea string
		archiveFiles  int
		wantDownload  bool
		wantSuccess   bool
	}{
		{"unique match", [][2]string{{match, testGSIData}}, "", 1, true, true},
		{"missing dataset", nil, "", 1, false, false},
		{"different day", [][2]string{{strings.ReplaceAll(match, "20日", "21日"), testGSIData}}, "", 1, false, false},
		{"contradictory years", [][2]string{{strings.ReplaceAll(match, "令和8年8月", "令和8年（2025年）8月"), testGSIData}}, "", 1, false, false},
		{"earlier capture", [][2]string{{strings.ReplaceAll(match, "2時", "1時"), testGSIData}}, "", 1, false, false},
		{"only publication time", [][2]string{{strings.ReplaceAll(match, "2時時点", "2時公開"), testGSIData}}, "", 1, false, false},
		{"different river", [][2]string{{strings.ReplaceAll(match, "入間川", "越辺川"), testGSIData}}, "", 1, false, false},
		{"partial overlap", [][2]string{{strings.ReplaceAll(match, "入間川", "入間川・越辺川"), testGSIData}}, "", 1, false, false},
		{"identical names without basin or prefecture", [][2]string{{strings.ReplaceAll(match, "荒川水系 ", ""), testGSIData}}, "", 1, false, false},
		{"different prefecture", [][2]string{{strings.ReplaceAll(match, "荒川水系 ", "東京都 荒川水系 "), testGSIData}}, "", 1, false, false},
		{"untrusted URL", [][2]string{{match, "https://gsi.go.jp.example/map.zip"}}, "", 1, false, false},
		{"overlapping forecast areas", [][2]string{{match, testGSIData}}, equivalentForecastArea, 1, false, false},
		{"two episodes in one forecast area", [][2]string{{match, testGSIData}}, testIrumaArea, 1, false, false},
		{"two possible maps", [][2]string{{match, testGSIData}, {strings.ReplaceAll(match, "2時", "3時"), testGSIData + ".zip"}}, "", 1, false, false},
		{"second possible map has no capture time", [][2]string{{match, testGSIData}, {strings.ReplaceAll(match, "2時時点", "2時公開"), testGSIData + ".zip"}}, "", 1, false, false},
		{"archive contents ambiguous", [][2]string{{match, testGSIData}}, "", 2, true, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			statePath := filepath.Join(t.TempDir(), "state.json")
			open := func() *API {
				t.Helper()
				a, err := newTestDemo(func() time.Time { return at.Add(time.Hour) }, statePath)
				if err != nil {
					t.Fatal(err)
				}
				return a
			}
			a := open()
			register := func(area string, reportedAt time.Time) {
				t.Helper()
				var report receivedFloodReport
				if err := xml.Unmarshal([]byte(floodXML(area, "51", "通常", "発表", "1", reportedAt, time.Second)), &report.jmaFloodReport); err != nil {
					t.Fatal(err)
				}
				if err := a.registerFloodReport(report); err != nil {
					t.Fatal(err)
				}
			}
			register(testIrumaArea, at)
			id := a.data.FloodAreas[testIrumaArea].DisasterID
			if test.competingArea != "" {
				register(test.competingArea, at.Add(15*time.Minute))
			}
			var archive bytes.Buffer
			writer := zip.NewWriter(&archive)
			for i := range test.archiveFiles {
				entry, err := writer.Create(fmt.Sprintf("輪郭線%d.geojson", i))
				if err != nil {
					t.Fatal(err)
				}
				if _, err := io.WriteString(entry, geometry); err != nil {
					t.Fatal(err)
				}
			}
			if err := writer.Close(); err != nil {
				t.Fatal(err)
			}
			downloads := 0
			catalog := gsiCatalog{client: &http.Client{Transport: gsiTransport(func(req *http.Request) (*http.Response, error) {
				var body io.Reader
				switch req.URL.String() {
				case gsiDisasterIndex:
					body = strings.NewReader(`<a href="  ` + testGSIPage + `">令和8年（2026年）8月20日の大雨に関する情報</a>`)
				case gsiHistoricalIndex:
					body = strings.NewReader(`<h1>災害関連情報一覧</h1>`)
				case testGSIPage:
					body = strings.NewReader(gsiFixturePage(test.captions...))
				case testGSIData:
					downloads++
					body = bytes.NewReader(archive.Bytes())
				default:
					t.Fatalf("unexpected fetch: %s", req.URL)
				}
				return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(body)}, nil
			})}}
			err := catalog.assessFloods(context.Background(), a)
			if (err != nil) != (test.archiveFiles > 1) {
				t.Fatalf("unexpected scan error: %v", err)
			}
			if (downloads != 0) != test.wantDownload {
				t.Fatalf("unexpected ZIP downloads: %d", downloads)
			}
			d := a.data.Disasters[id]
			if !test.wantSuccess {
				if d.AssessmentStatus != awaitingInundation || len(a.data.Assessments) != 0 ||
					len(a.data.Projects) != 0 || len(a.data.Allocations) != 0 {
					t.Fatalf("ambiguous or missing data advanced the flood assessment: %+v", d)
				}
				return
			}
			if d.AssessmentStatus != floodAssessed || d.InundationSource != testGSIPage || d.InundationDownload != testGSIData ||
				!d.InundationObservedAt.Equal(at.Add(50*time.Minute)) {
				t.Fatalf("assessment provenance was not saved: %+v", d)
			}
			a = open()
			if err := catalog.assessFloods(context.Background(), a); err != nil {
				t.Fatal(err)
			}
			if downloads != 1 || len(a.data.Allocations) != 1 || a.data.Allocations[0].ResidentID != "resident-a" {
				t.Fatalf("expected one saved eligible household and no repeated download, got %d downloads, %+v", downloads, a.data.Allocations)
			}
		})
	}
}

func TestGSICatalogDoesNotInferTheMainArakawaFromTheBasinName(t *testing.T) {
	d := disaster{EventID: "830304000100", Region: "埼玉県"}
	if gsiCaption("浸水推定図「荒川水系荒川」", 2026).matchesArea(d) ||
		gsiCaption("浸水推定図「新潟県荒川水系荒川」", 2026).matchesArea(d) ||
		!gsiCaption("浸水推定図「埼玉県荒川水系荒川」", 2026).matchesArea(d) {
		t.Fatal("main-stem Arakawa must be identified by prefecture")
	}
}

func TestGSICatalogMatchesNextDayOnlyDuringConfirmedFlooding(t *testing.T) {
	page, err := url.Parse(testGSIPage)
	if err != nil {
		t.Fatal(err)
	}
	data := gsiFixturePage([2]string{"大雨による浸水推定図（荒川水系 入間川）", testGSIData})
	data = strings.Replace(data, `<div class="base_txt">`, `<div class="base_txt">
この地図は、ヘリコプターが8月21日9時頃に撮影した画像を用いて作成しています。<br><br>`, 1)
	maps, err := gsiPageMaps([]byte(data), page)
	if err != nil || len(maps) != 1 || maps[0].observedAt.IsZero() {
		t.Fatalf("expected the observation time in the single map's description: %+v, %v", maps, err)
	}
	d := disaster{
		ID: "flood", EventID: testIrumaArea, Region: "埼玉県",
		ObservedAt: time.Date(2026, 8, 20, 22, 0, 0, 0, japanTime),
	}
	if match := findGSIMap(d, []disaster{d}, maps); match.download != "" {
		t.Fatalf("an unconfirmed day should remain pending: %+v", match)
	}
	d.FloodConfirmedThrough = time.Date(2026, 8, 21, 10, 0, 0, 0, japanTime)
	if match := findGSIMap(d, []disaster{d}, maps); match.download != testGSIData {
		t.Fatalf("expected a match during the confirmed flood window: %+v", match)
	}
}
