package api

import (
	"bytes"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/kasa-kasa-kasa/ft_xrpl2026/backend/internal/settlement"
)

func TestLegacyStateDropsTransactionDetailsOnOpen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	before := []byte(`{"Mode":"mock","Allocations":[{"grant_id":"grant_1","amount":"1.00","status":"claimable","Results":{"create":{"Escrow":{"Owner":"legacy-owner","Sequence":123},"TxHash":"legacy-hash","Status":"succeeded"}}}]}`)
	if err := os.WriteFile(path, before, 0600); err != nil {
		t.Fatal(err)
	}
	a, err := newTestDemo(time.Now, path)
	if err != nil {
		t.Fatal(err)
	}
	if a.data.Allocations[0].Results[settlement.Create] != settlement.Succeeded || !usesBudget(a.data.Allocations[0]) {
		t.Fatal("migration lost the confirmed reservation")
	}
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(after, []byte("legacy-hash")) || bytes.Contains(after, []byte("legacy-owner")) ||
		bytes.Contains(after, []byte("Sequence")) || !bytes.Contains(after, []byte(`"create":"succeeded"`)) {
		t.Fatalf("expected a status-only snapshot: %s", after)
	}
	a, err = newTestDemo(time.Now, path)
	if err != nil || a.data.Allocations[0].Status != claimable {
		t.Fatalf("cannot reopen migrated snapshot: %v", err)
	}
}

func TestProjectDonationListShowsOnlyPublicFieldsInDateAndIDOrder(t *testing.T) {
	at := time.Date(2026, 12, 11, 1, 0, 0, 0, time.UTC)
	a, err := newTestDemo(func() time.Time { return at }, "")
	if err != nil {
		t.Fatal(err)
	}
	a.data.Projects["project"] = project{ID: "project"}
	request(t, a, http.MethodGet, "/projects/missing/donations", "", nil, http.StatusNotFound)
	empty := request(t, a, http.MethodGet, "/projects/project/donations", "", nil, http.StatusOK)
	if strings.TrimSpace(string(empty)) != `{"items":[]}` {
		t.Fatalf("unexpected empty list: %s", empty)
	}
	for _, d := range []struct {
		id, project string
		opens       time.Time
	}{
		{"future", "project", at.Add(time.Hour)}, {"b", "project", at}, {"a", "project", at},
		{"ended", "project", at.Add(-time.Hour)}, {"excluded", "other", at},
	} {
		a.data.Donations[d.id] = donation{ID: d.id, DonationRequest: DonationRequest{
			ProjectID: d.project, DonorID: municipalityID, OpensAt: d.opens, ClosesAt: d.opens.Add(time.Minute),
			Budget: "1.00", Policies: []policy{{GrantAmount: "1.00"}},
		}}
	}
	body := request(t, a, http.MethodGet, "/projects/project/donations", "", nil, http.StatusOK)
	if bytes.Contains(body, []byte(`"budget"`)) || bytes.Contains(body, []byte(`"policies"`)) {
		t.Fatalf("private donation fields in public list: %s", body)
	}
	got := readJSON[struct{ Items []donationSummary }](t, body).Items
	want := []string{"ended", "a", "b", "future"}
	if len(got) != len(want) {
		t.Fatalf("unexpected list: %s", body)
	}
	for i, id := range want {
		if got[i].ID != id || got[i].DonorName == "" {
			t.Fatalf("unexpected item %d: %+v", i, got[i])
		}
	}
}
