package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/kasa-kasa-kasa/ft_xrpl2026/backend/internal/settlement"
	"github.com/labstack/echo/v4"
)

func request(t *testing.T, api *API, method, path, actor string, body any, want int) []byte {
	t.Helper()
	encoded, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	e := echo.New()
	api.Register(e)
	req := httptest.NewRequest(method, path, strings.NewReader(string(encoded)))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	if actor != "" {
		req.Header.Set(echo.HeaderAuthorization, "Bearer demo-"+actor)
	}
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != want {
		t.Fatalf("%s %s = %d, want %d: %s", method, path, rec.Code, want, rec.Body)
	}
	return rec.Body.Bytes()
}

func readJSON[T any](t *testing.T, body []byte) T {
	t.Helper()
	var result T
	if err := json.Unmarshal(body, &result); err != nil {
		t.Fatal(err)
	}
	return result
}

func TestFloodAllocationAndRestart(t *testing.T) {
	at := time.Date(2026, 12, 11, 1, 0, 0, 0, time.UTC)
	clock := func() time.Time { return at }
	path := filepath.Join(t.TempDir(), "state.json")
	open := func() *API {
		t.Helper()
		a, err := NewDemo(clock, path)
		if err != nil {
			t.Fatal(err)
		}
		return a
	}
	a := open()
	if got := request(t, a, "GET", "/me/grants", "resident-a", nil, 200); strings.TrimSpace(string(got)) != `{"items":[]}` {
		t.Fatalf("empty grant list = %s", got)
	}
	request(t, a, "POST", "/demo/flood/replay", municipalityID, nil, 201)
	request(t, a, "POST", "/demo/flood/replay", municipalityID, nil, 200)
	if len(a.data.Allocations) != 2 || len(a.data.Projects) != 1 {
		t.Fatal("replay duplicated allocations or projects")
	}
	disasters := readJSON[struct{ Items []disaster }](t, request(t, a, "GET",
		"/disasters?region=%E6%9D%B1%E4%BA%AC%E9%83%BD", "", nil, 200))
	if len(disasters.Items) != 1 {
		t.Fatal("registered disaster missing")
	}
	disasterPath := "/disasters/" + disasters.Items[0].ID + "/projects"
	p := readJSON[project](t, request(t, a, "POST", "/projects", municipalityID, project{
		DisasterIDs: []string{disasters.Items[0].ID}, Name: "本支援", CreatorID: municipalityID,
		OpensAt: at, ClosesAt: at.Add(time.Hour),
	}, 201))
	projects := readJSON[struct{ Items []project }](t, request(t, a, "GET", disasterPath, "", nil, 200))
	if len(projects.Items) != 2 {
		t.Fatal("emergency and municipal projects should both be visible")
	}
	level := 2
	fund := DonationRequest{
		ProjectID: p.ID, DonorID: municipalityID, Budget: "49.99",
		OpensAt: at, ClosesAt: p.ClosesAt,
		Policies: []policy{{GrantAmount: "40.00", DamageLevelFrom: &level}, {GrantAmount: "50.00", DamageLevelFrom: &level}},
	}
	request(t, a, "POST", "/donations", municipalityID, fund, 409)
	fund.Budget = "50.00"
	preview := readJSON[donationDetail](t, request(t, a, "POST", "/donations?preview=true", municipalityID, fund, 200))
	if preview.EligibleNumber != 1 || preview.PlannedBudget != "50.00" || len(a.data.Allocations) != 2 {
		t.Fatalf("unexpected preview or side effect: %+v", preview)
	}
	detail := readJSON[donationDetail](t, request(t, a, "POST", "/donations", municipalityID, fund, 201))
	if detail.UsedBudget != "50.00" {
		t.Fatalf("reservation missing: %+v", detail)
	}
	if err := a.Reconcile(context.Background()); err != nil {
		t.Fatal(err)
	}
	// Restart after submitting the creates and before simulated finality.
	a = open()
	if err := a.Reconcile(context.Background()); err != nil {
		t.Fatal(err)
	}
	for _, residentID := range []string{"resident-a", "resident-b"} {
		grants := readJSON[struct{ Items []Grant }](t, request(t, a, "GET", "/me/grants", residentID, nil, 200))
		if len(grants.Items) != map[string]int{"resident-a": 2, "resident-b": 1}[residentID] {
			t.Fatalf("%s got unexpected grants: %+v", residentID, grants.Items)
		}
	}
	a = open()
	detail = readJSON[donationDetail](t, request(t, a, http.MethodGet, "/donations/"+detail.ID, municipalityID, nil, 200))
	if detail.DonatedNumber != 1 || detail.UsedBudget != "50.00" {
		t.Fatalf("saved donation incorrect: %+v", detail)
	}
	allocation := a.data.Allocations[2]
	saved := allocation.Results[settlement.Create]
	lookup, err := a.service.Lookup(context.Background(), allocation.ID, settlement.Create)
	if err != nil || saved != lookup || lookup.TxHash == "" {
		t.Fatalf("persisted settlement cannot be reconciled: %v, %+v", err, lookup)
	}
	if a.data.Assessments[disasters.Items[0].ID]["resident-a"].AssessedAt.IsZero() {
		t.Fatal("assessment audit trail missing")
	}
}
