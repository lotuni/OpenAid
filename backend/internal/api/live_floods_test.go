package api

import (
	"context"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

const testIrumaArea = "830304007100"

func floodXML(area, kind, status, infoType, serial string, at time.Time, delay time.Duration) string {
	return fmt.Sprintf(`<Report xmlns="http://xml.kishou.go.jp/jmaxml1/">
	<Control><Title>指定河川洪水予報</Title><Status>%s</Status><DateTime>%s</DateTime></Control>
	<Head xmlns="http://xml.kishou.go.jp/jmaxml1/informationBasis1/">
		<Title>入間川・小畔川レベル５氾濫特別警報</Title><ReportDateTime>%s</ReportDateTime>
		<EventID>%s</EventID><InfoType>%s</InfoType><Serial>%s</Serial>
		<Headline><Information type="指定河川洪水予報（予報区域）">
			<Item><Kind><Code>%s</Code></Kind><Areas><Area><Code>%s</Code></Area></Areas></Item>
		</Information><Information type="指定河川洪水予報（府県予報区等）">
			<Item><Areas><Area><Name>埼玉県</Name><Code>110000</Code></Area></Areas></Item>
		</Information></Headline>
	</Head></Report>`, status, at.Add(delay).Format(time.RFC3339), at.Format(time.RFC3339), area, infoType, serial, kind, area)
}

func TestFloodFeedWaitsForMatchingInundationAcrossRestart(t *testing.T) {
	at := time.Date(2026, 8, 20, 3, 10, 0, 0, time.UTC)
	var downloads atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/xml/feed/extra.xml", "/xml/feed/extra_l.xml":
			fmt.Fprint(w, `<feed xmlns="http://www.w3.org/2005/Atom">
			<entry><link href="/xml/data/20260820031030_0_VXKO54_110000.xml"/></entry>
			<entry><link href="/xml/data/20260820031030_0_VPWW54_110000.xml"/></entry>
			</feed>`)
		case "/xml/data/20260820031030_0_VXKO54_110000.xml":
			downloads.Add(1)
			fmt.Fprint(w, floodXML(testIrumaArea, "51", "通常", "発表", "3", at, 30*time.Second))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	root, err := url.Parse(server.URL + "/xml/")
	if err != nil {
		t.Fatal(err)
	}
	feed := floodFeed{root: root, client: server.Client(), seen: make(map[string]time.Time)}
	directory := t.TempDir()
	open := func() *API {
		t.Helper()
		a, err := newTestDemo(func() time.Time { return at.Add(time.Hour) }, filepath.Join(directory, "state.json"))
		if err != nil {
			t.Fatal(err)
		}
		return a
	}
	a := open()
	for range 2 {
		if err := feed.poll(context.Background(), a, true); err != nil {
			t.Fatal(err)
		}
	}
	if got := downloads.Load(); got != 1 {
		t.Fatalf("downloaded the same bulletin %d times", got)
	}

	a = open()
	disasters := readJSON[struct{ Items []disaster }](t, request(t, a, http.MethodGet, "/disasters", "", nil, 200))
	if len(disasters.Items) != 1 || disasters.Items[0].AssessmentStatus != awaitingInundation {
		t.Fatalf("expected one pending disaster after restart, got %+v", disasters.Items)
	}
	d := disasters.Items[0]
	request(t, a, http.MethodPost, "/projects", municipalityID, project{
		DisasterIDs: []string{d.ID}, Name: "本支援", CreatorID: municipalityID,
		OpensAt: a.now(), ClosesAt: a.now().Add(time.Hour),
	}, http.StatusConflict)
	if err := a.importFloodInundation(directory); err != nil {
		t.Fatal(err)
	}
	if len(a.data.Assessments) != 0 || len(a.data.Allocations) != 0 || len(a.data.Projects) != 0 {
		t.Fatal("created assessments, allocations or projects without GeoJSON")
	}

	input := inundationFile{
		DisasterID: d.ID, ForecastAreaCode: d.EventID, BulletinReportedAt: at.AddDate(0, 0, -1),
		SourceURL: "https://www.gsi.go.jp/BOUSAI/example.html",
		GeoJSON: json.RawMessage(`{"type":"FeatureCollection","features":[{"type":"Feature","geometry":{
			"type":"Polygon","coordinates":[[[139.520,35.9438],[139.522,35.9438],[139.522,35.945],
			[139.520,35.945],[139.520,35.9438]]]}}]}`),
	}
	writeInput := func(in inundationFile) {
		t.Helper()
		payload, err := json.Marshal(in)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(directory, d.ID+".json"), payload, 0600); err != nil {
			t.Fatal(err)
		}
	}
	writeInput(input)
	if err := a.importFloodInundation(directory); err == nil || !strings.Contains(err.Error(), "does not match") {
		t.Fatalf("expected rejection of another flood's map, got %v", err)
	}
	if len(a.data.Assessments) != 0 || len(a.data.Allocations) != 0 {
		t.Fatal("assessed or allocated using another flood's map")
	}

	input.BulletinReportedAt = at
	invalid := input
	invalid.GeoJSON = json.RawMessage(`{"type":"FeatureCollection","features":[{"type":"Feature","geometry":{
		"type":"Polygon","coordinates":[[[139.52,35.94],[139.52,35.94],[139.52,35.94],[139.52,35.94]]]}}]}`)
	writeInput(invalid)
	if err := a.importFloodInundation(directory); err == nil || len(a.data.Assessments) != 0 {
		t.Fatalf("invalid map should leave the disaster pending: %v", err)
	}

	writeInput(input)
	if err := a.importFloodInundation(directory); err != nil {
		t.Fatal(err)
	}
	a = open()
	if err := a.importFloodInundation(directory); err != nil {
		t.Fatal(err)
	}
	if got := a.data.Disasters[d.ID]; got.AssessmentStatus != floodAssessed || got.InundationSource != input.SourceURL {
		t.Fatalf("expected persisted assessment and provenance, got %+v", got)
	}
	if len(a.data.Allocations) != 1 || a.data.Allocations[0].ResidentID != "resident-a" {
		t.Fatalf("expected exactly one allocation for the home inside the polygon, got %+v", a.data.Allocations)
	}
	reconcileFlow(t, a)
	reconcileFlow(t, a)
	grants := readJSON[struct{ Items []Grant }](t, request(t, a, http.MethodGet, "/me/grants", "resident-a", nil, 200))
	if len(grants.Items) != 1 || grants.Items[0].Amount != "25.00" || grants.Items[0].Status != claimable {
		t.Fatalf("unexpected resident A grants: %+v", grants.Items)
	}
}

func TestFloodFeedDistinguishesEpisodesAndWithdrawals(t *testing.T) {
	at := time.Date(2026, 8, 20, 3, 10, 0, 0, time.UTC)
	a, err := newTestDemo(func() time.Time { return at }, "")
	if err != nil {
		t.Fatal(err)
	}
	register := func(area, code, status, infoType, serial string, reportedAt time.Time, delay time.Duration) {
		t.Helper()
		var report receivedFloodReport
		if err := xml.Unmarshal([]byte(floodXML(area, code, status, infoType, serial, reportedAt, delay)), &report.jmaFloodReport); err != nil {
			t.Fatal(err)
		}
		if err := a.registerFloodReport(report); err != nil {
			t.Fatal(err)
		}
	}
	register("840401000100", "51", "通常", "発表", "1", at, time.Second) // Same name, another watershed.
	register(testIrumaArea, "51", "訓練", "発表", "1", at, time.Second)
	register(testIrumaArea, "41", "通常", "発表", "1", at, 2*time.Second)
	if len(a.data.Disasters) != 0 {
		t.Fatal("unrelated, training, or lower-level report created a disaster")
	}
	register(testIrumaArea, "51", "通常", "発表", "2", at.Add(time.Hour), time.Second)
	first := a.data.FloodAreas[testIrumaArea].DisasterID
	register(testIrumaArea, "53", "通常", "発表", "3", at.Add(2*time.Hour), time.Second)
	if first == "" || a.data.FloodAreas[testIrumaArea].DisasterID != first || len(a.data.Disasters) != 1 {
		t.Fatal("follow-up report did not stay in the first episode")
	}
	register(testIrumaArea, "10", "通常", "発表", "4", at.Add(3*time.Hour), time.Second)
	later := at.AddDate(0, 0, 2)
	register(testIrumaArea, "51", "通常", "発表", "1", later, time.Second)
	second := a.data.FloodAreas[testIrumaArea].DisasterID
	register(testIrumaArea, "", "通常", "取消", "1", later, 2*time.Second)
	if second == "" || first == second ||
		a.data.Disasters[first].AssessmentStatus != awaitingInundation ||
		a.data.Disasters[second].AssessmentStatus != floodCancelled {
		t.Fatalf("unexpected episode states: %+v", a.data.Disasters)
	}
}
