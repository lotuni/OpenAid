package api

import (
	"context"
	"testing"
	"time"

	"github.com/kasa-kasa-kasa/ft_xrpl2026/backend/internal/settlement"
)

func TestDonationDashboard(t *testing.T) {
	at := time.Date(2026, 12, 11, 1, 0, 0, 0, time.UTC)
	api, err := newTestDemo(func() time.Time { return at }, "")
	if err != nil {
		t.Fatal(err)
	}
	// Two residents share an inundated home so the dashboard can cover claim and refund in one donation.
	second := api.residents["resident-b"]
	second.Home = api.residents["resident-a"].Home
	api.residents[second.ID] = second
	request(t, api, "POST", "/demo/flood/replay", municipalityID, nil, 201)
	opensAt, closesAt := at.Add(time.Minute), at.Add(2*time.Minute)
	fund := readJSON[donationDetail](t, request(t, api, "POST", "/donations", npoID, DonationRequest{
		ProjectID: "project_arakawa_emergency", DonorID: npoID, Budget: "25",
		OpensAt: opensAt, ClosesAt: closesAt, Policies: []policy{{GrantAmount: "10.00"}},
	}, 201))
	path := "/donations/" + fund.ID + "/dashboard"
	request(t, api, "GET", path, "", nil, 401)
	request(t, api, "GET", "/donations/unknown/dashboard", npoID, nil, 404)

	check := func(used string, expected map[string]dashboardTotal) {
		t.Helper()
		body := request(t, api, "GET", path, npoID, nil, 200)
		result := readJSON[donationDashboard](t, body)
		if result.DonationID != fund.ID || result.ProjectID != fund.ProjectID || result.DonorID != npoID ||
			!result.AsOf.Equal(at) || result.Budget != "25.00" || result.UsedBudget != used || len(result.Totals) != 5 {
			t.Fatalf("unexpected dashboard: %s", body)
		}
		for _, status := range []string{claimable, processing, received, "refund_pending", "refunded"} {
			want := dashboardTotal{Amount: "0.00"}
			if total, ok := expected[status]; ok {
				want = total
			}
			if result.Totals[status] != want {
				t.Errorf("%s = %+v, want %+v", status, result.Totals[status], want)
			}
		}
	}
	ctx := context.Background()
	reconcile := func() {
		t.Helper()
		if err := api.Reconcile(ctx); err != nil {
			t.Fatal(err)
		}
	}
	check("20.00", nil)
	reconcile()
	reconcile()
	check("20.00", nil)

	at = opensAt
	check("20.00", map[string]dashboardTotal{claimable: {Count: 2, Amount: "20.00"}})
	grants := readJSON[struct{ Items []Grant }](t, request(t, api, "GET", "/me/grants", "resident-a", nil, 200))
	for _, grant := range grants.Items {
		if grant.DonationID != fund.ID {
			continue
		}
		request(t, api, "POST", "/accept", "resident-a", map[string]string{"grant_id": grant.ID}, 202)
		reconcile()
		if _, err := api.demo.Resolve(grant.ID, settlement.Claim, ""); err != nil {
			t.Fatal(err)
		}
	}

	one := dashboardTotal{Count: 1, Amount: "10.00"}
	at = closesAt
	check("20.00", map[string]dashboardTotal{processing: one, "refund_pending": one})
	reconcile()
	check("20.00", map[string]dashboardTotal{received: one, "refund_pending": one})
	reconcile()
	check("10.00", map[string]dashboardTotal{received: one, "refunded": one})
}
