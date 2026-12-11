package api

import (
	"context"
	"encoding/json"
	"errors"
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

func TestDonationDamageLevelRange(t *testing.T) {
	at := time.Date(2026, 12, 11, 1, 0, 0, 0, time.UTC)
	api, err := NewDemo(func() time.Time { return at }, "")
	if err != nil {
		t.Fatal(err)
	}
	request(t, api, "POST", "/demo/flood/replay", municipalityID, nil, 201)
	below, zero, ten, above := -1, 0, 10, 11
	for _, tc := range []struct {
		name     string
		from, to *int
		status   int
		eligible int
	}{
		{"full range", &zero, &ten, 200, 2},
		{"zero only", nil, &zero, 200, 1},
		{"ten only", &ten, nil, 200, 0},
		{"negative lower bound", &below, nil, 400, 0},
		{"lower bound above ten", &above, nil, 400, 0},
		{"upper bound above ten", nil, &above, 400, 0},
		{"reversed bounds", &ten, &zero, 400, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := request(t, api, "POST", "/donations?preview=true", municipalityID, DonationRequest{
				ProjectID: "project_arakawa_emergency", DonorID: municipalityID, Budget: "20.00",
				OpensAt: at, ClosesAt: at.Add(time.Hour),
				Policies: []policy{{GrantAmount: "10.00", DamageLevelFrom: tc.from, DamageLevelTo: tc.to}},
			}, tc.status)
			if tc.status == 200 && readJSON[donationDetail](t, body).EligibleNumber != tc.eligible {
				t.Fatalf("unexpected number of eligible residents: %s", body)
			}
		})
	}
}

func TestListProjectDonations(t *testing.T) {
	at := time.Date(2026, 12, 11, 1, 0, 0, 0, time.UTC)
	api, err := NewDemo(func() time.Time { return at }, "")
	if err != nil {
		t.Fatal(err)
	}
	request(t, api, "POST", "/demo/flood/replay", municipalityID, nil, 201)
	p := readJSON[project](t, request(t, api, "POST", "/projects", municipalityID, project{
		DisasterIDs: []string{"disaster_arakawa_flood"}, Name: "本支援", CreatorID: municipalityID,
		OpensAt: at, ClosesAt: at.Add(time.Hour),
	}, 201))
	path := "/projects/" + p.ID + "/donations"
	if body := request(t, api, "GET", path, "", nil, 200); strings.TrimSpace(string(body)) != `{"items":[]}` {
		t.Fatalf("empty donation list = %s", body)
	}
	request(t, api, "GET", "/projects/unknown/donations", "", nil, 404)

	create := func(donorID string, opensAt time.Time) donationDetail {
		t.Helper()
		return readJSON[donationDetail](t, request(t, api, "POST", "/donations", donorID, DonationRequest{
			ProjectID: p.ID, DonorID: donorID, Budget: "20.00", OpensAt: opensAt, ClosesAt: p.ClosesAt,
			Policies: []policy{{GrantAmount: "10.00"}},
		}, 201))
	}
	npo := create(npoID, at.Add(time.Minute))
	city := create(municipalityID, at)
	body := request(t, api, "GET", path, "", nil, 200)
	result := readJSON[struct{ Items []donationSummary }](t, body)
	if len(result.Items) != 2 || result.Items[0].ID != city.ID || result.Items[1].ID != npo.ID ||
		result.Items[0].DonorName != "自治体" || result.Items[1].DonorName != "NPO" {
		t.Fatalf("unexpected project donation list: %s", body)
	}
	for _, field := range []string{`"budget"`, `"policies"`, `"tx_hash"`} {
		if strings.Contains(string(body), field) {
			t.Fatalf("public list exposed %s: %s", field, body)
		}
	}
	request(t, api, "GET", "/donations/"+city.ID, "", nil, 401)
	request(t, api, "GET", "/donations/"+city.ID, npoID, nil, 404)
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
	if err != nil || saved.Status != lookup.Status || lookup.TxHash == "" {
		t.Fatalf("persisted settlement cannot be reconciled: %v, %+v", err, lookup)
	}
	if a.data.Assessments[disasters.Items[0].ID]["resident-a"].AssessedAt.IsZero() {
		t.Fatal("assessment audit trail missing")
	}
}

func TestTwoDonorsAndExpiredGrantRefund(t *testing.T) {
	at := time.Date(2026, 12, 11, 1, 0, 0, 0, time.UTC)
	clock := func() time.Time { return at }
	path := filepath.Join(t.TempDir(), "state.json")
	a, err := NewDemo(clock, path)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	reconcile := func() {
		t.Helper()
		if err := a.Reconcile(ctx); err != nil {
			t.Fatal(err)
		}
	}
	request(t, a, "POST", "/demo/flood/replay", municipalityID, nil, 201)
	p := readJSON[project](t, request(t, a, "POST", "/projects", municipalityID, project{
		DisasterIDs: []string{"disaster_arakawa_flood"}, Name: "本支援", CreatorID: municipalityID,
		OpensAt: at, ClosesAt: at.Add(time.Hour),
	}, 201))
	level := 2
	create := func(id, amount string, deadline time.Time) donationDetail {
		t.Helper()
		return readJSON[donationDetail](t, request(t, a, "POST", "/donations", id, DonationRequest{
			ProjectID: p.ID, DonorID: id, Budget: amount, OpensAt: at, ClosesAt: deadline,
			Policies: []policy{{GrantAmount: amount, DamageLevelFrom: &level}},
		}, 201))
	}
	city := create(municipalityID, "40.00", p.ClosesAt)
	npo := create(npoID, "30.00", p.ClosesAt)
	short := create(npoID, "10.00", at.Add(time.Minute))

	reconcile()
	reconcile()
	list := readJSON[struct{ Items []Grant }](t, request(t, a, "GET", "/me/grants", "resident-a", nil, 200))
	grantIDs := map[string]string{}
	for _, grant := range list.Items {
		grantIDs[grant.DonationID] = grant.ID
	}
	if grantIDs[city.ID] == grantIDs[npo.ID] || grantIDs[short.ID] == "" {
		t.Fatalf("each grant needs a distinct ID: %+v", grantIDs)
	}
	acceptGrant := func(id string, want int) {
		t.Helper()
		request(t, a, "POST", "/accept", "resident-a", map[string]string{"grant_id": id}, want)
	}
	acceptGrant(grantIDs[city.ID], 202)
	acceptGrant(grantIDs[npo.ID], 202)
	reconcile()
	reconcile()

	summary := func(owner string) fundingSummary {
		t.Helper()
		body := request(t, a, "GET", "/donors/me/summary", owner, nil, 200)
		if strings.Contains(string(body), "latitude") || strings.Contains(string(body), "address") {
			t.Fatalf("private assessment exposed: %s", body)
		}
		return readJSON[struct{ Items []fundingSummary }](t, body).Items[0]
	}
	at = at.Add(time.Minute)
	acceptGrant(grantIDs[short.ID], 409)
	reconcile()
	if got := summary(npoID); got.AvailableBudget != "960.00" || got.Regions[0].RefundedCount != 0 {
		t.Fatalf("pending cancellation released the budget: %+v", got)
	}
	a, err = NewDemo(clock, path)
	if err != nil {
		t.Fatal(err)
	}
	reconcile()
	if got := summary(npoID); got.AvailableBudget != "970.00" || len(got.Regions) != 1 ||
		got.Regions[0].Region != "東京都" || got.Regions[0].ReceivedCount != 1 ||
		got.Regions[0].ReceivedAmount != "30.00" || got.Regions[0].RefundedCount != 1 ||
		got.Regions[0].RefundedAmount != "10.00" {
		t.Fatalf("incorrect NPO totals: %+v", got)
	}
	if got := summary(municipalityID); got.AvailableBudget != "960.00" ||
		got.Regions[0].ReceivedAmount != "40.00" || got.Regions[0].RefundedCount != 0 {
		t.Fatalf("incorrect municipal totals: %+v", got)
	}
	hashes := map[string]bool{}
	for _, entry := range []struct {
		DonorID    string
		DonationID string
		Operation  settlement.Operation
	}{
		{municipalityID, city.ID, settlement.Claim},
		{npoID, npo.ID, settlement.Claim},
		{npoID, short.ID, settlement.Refund},
	} {
		endpoint := "/donations/" + entry.DonationID + "/transactions"
		transactions := readJSON[struct{ Items []transaction }](t, request(t, a, "GET", endpoint, entry.DonorID, nil, 200))
		if len(transactions.Items) != 2 {
			t.Fatalf("expected create and %s: %+v", entry.Operation, transactions.Items)
		}
		tx := transactions.Items[1]
		if tx.Operation != entry.Operation || tx.Status != settlement.Succeeded || tx.TxHash == "" || hashes[tx.TxHash] {
			t.Fatalf("invalid release evidence: %+v", tx)
		}
		hashes[tx.TxHash] = true
	}
	request(t, a, "GET", "/donations/"+city.ID+"/transactions", npoID, nil, 404)
}

type ambiguousClaim struct {
	*settlement.Mock
	submissions int
}

func (s *ambiguousClaim) ClaimEscrow(ctx context.Context, id string) (settlement.Result, error) {
	s.submissions++
	if _, err := s.Mock.ClaimEscrow(ctx, id); err != nil {
		return settlement.Result{}, err
	}
	return settlement.Result{}, context.DeadlineExceeded
}

func TestClaimTimeoutReconcilesBeforeRetry(t *testing.T) {
	at := time.Date(2026, 12, 11, 1, 0, 0, 0, time.UTC)
	clock := func() time.Time { return at }
	a, err := NewDemo(clock, "")
	if err != nil {
		t.Fatal(err)
	}
	service := &ambiguousClaim{Mock: a.demo}
	a.service = service
	ctx := context.Background()
	request(t, a, "POST", "/demo/flood/replay", municipalityID, nil, 201)
	for range 2 {
		if err := a.Reconcile(ctx); err != nil {
			t.Fatal(err)
		}
	}
	first := a.data.Allocations[0]
	request(t, a, "POST", "/accept", first.ResidentID, map[string]string{"grant_id": first.ID}, 202)
	if err := a.Reconcile(ctx); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected ambiguous timeout, got %v", err)
	}
	if err := a.Reconcile(ctx); err != nil {
		t.Fatal(err)
	}
	if service.submissions != 1 || a.data.Allocations[0].Status != received {
		t.Fatalf("sent %d claims, status %s", service.submissions, a.data.Allocations[0].Status)
	}
}
