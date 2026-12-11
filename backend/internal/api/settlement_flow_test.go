package api

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/kasa-kasa-kasa/ft_xrpl2026/backend/internal/settlement"
)

func connectedFixture(t *testing.T, clock func() time.Time) (*API, *settlement.Mock) {
	t.Helper()
	mock := settlement.NewMock(clock)
	server := httptest.NewServer(settlement.Handler(mock))
	t.Cleanup(server.Close)
	client, err := settlement.NewHTTPClient(server.URL, "")
	if err != nil {
		t.Fatal(err)
	}
	a, err := newTestAPI(clock, client, filepath.Join(t.TempDir(), "grants.json"))
	if err != nil {
		t.Fatal(err)
	}
	return a, mock
}

func connectGrant(t *testing.T, a *API, mock *settlement.Mock, id string, deadline time.Time) {
	t.Helper()
	g := Grant{ID: id, DonationID: id, ProjectID: "project", Amount: "0.01", ClaimDeadline: deadline, Status: creating}
	a.data.Donations[id] = donation{ID: id, DonationRequest: DonationRequest{
		ProjectID: g.ProjectID, DonorID: municipalityID, Budget: g.Amount, OpensAt: a.now(), ClosesAt: deadline,
	}}
	a.data.Allocations = append(a.data.Allocations, &allocation{
		Grant: g, ResidentID: "resident-a",
		Terms: settlement.Grant{ID: id, FundingWallet: "demo-owner", RecipientWallet: "demo-resident-a",
			AmountRLUSD: g.Amount, ClaimDeadline: deadline},
		Results: make(operationStatuses),
	})
	reconcileFlow(t, a)
	if _, err := mock.Resolve(id, settlement.Create, ""); err != nil {
		t.Fatal(err)
	}
	reconcileFlow(t, a)
}

func reconcileFlow(t *testing.T, a *API) {
	t.Helper()
	if err := a.Reconcile(t.Context()); err != nil {
		t.Fatal(err)
	}
}

func TestAcceptThroughSettlementHTTP(t *testing.T) {
	at := time.Date(2026, 12, 11, 1, 0, 0, 0, time.UTC)
	a, mock := connectedFixture(t, func() time.Time { return at })
	const id = "grant-claim"
	connectGrant(t, a, mock, id, at.Add(time.Minute))
	body := map[string]string{"grant_id": id}
	request(t, a, http.MethodPost, "/api/accept", "resident-b", body, http.StatusNotFound)
	request(t, a, http.MethodPost, "/api/accept", "resident-a", body, http.StatusAccepted)
	request(t, a, http.MethodPost, "/accept", "resident-a", body, http.StatusConflict)
	reconcileFlow(t, a)
	reconcileFlow(t, a)
	pending, err := mock.Lookup(t.Context(), id, settlement.Claim)
	if err != nil || pending.Status != settlement.Pending || a.data.Allocations[0].Status != processing {
		t.Fatalf("claim must remain processing while pending: %+v", pending)
	}
	if _, err := mock.Resolve(id, settlement.Claim, ""); err != nil {
		t.Fatal(err)
	}
	reconcileFlow(t, a)
	final := a.data.Allocations[0]
	result, err := mock.Lookup(t.Context(), id, settlement.Claim)
	if err != nil || final.Status != received || final.Results[settlement.Claim] != settlement.Succeeded ||
		result.Status != settlement.Succeeded || result.TxHash == "" || result.TxHash != pending.TxHash {
		t.Fatalf("claim did not finalize with the original transaction: %+v", final)
	}
}

func TestExpiredRefundThroughSettlementHTTP(t *testing.T) {
	at := time.Date(2026, 12, 11, 1, 0, 0, 0, time.UTC)
	a, mock := connectedFixture(t, func() time.Time { return at })
	connectGrant(t, a, mock, "grant-refund", at.Add(time.Minute))
	connectGrant(t, a, mock, "grant-processing", at.Add(time.Minute))
	const endpoint = "/donations/grant-refund/dashboard"
	request(t, a, http.MethodGet, endpoint, "", nil, http.StatusUnauthorized)
	request(t, a, http.MethodGet, endpoint, npoID, nil, http.StatusNotFound)
	request(t, a, http.MethodPost, "/accept", "resident-a", map[string]string{"grant_id": "grant-processing"}, http.StatusAccepted)
	reconcileFlow(t, a)
	at = at.Add(time.Minute)
	reconcileFlow(t, a)
	pending := readJSON[donationDashboard](t, request(t, a, http.MethodGet, endpoint, municipalityID, nil, 200))
	if pending.UsedBudget != "0.01" || pending.Totals["refund_pending"] != (dashboardTotal{1, "0.01"}) ||
		pending.Totals["refunded"] != (dashboardTotal{0, "0.00"}) {
		t.Fatalf("budget changed before refund finality: %+v", pending)
	}
	claim := readJSON[donationDashboard](t, request(t, a, http.MethodGet,
		"/donations/grant-processing/dashboard", municipalityID, nil, 200))
	if claim.Totals[processing] != (dashboardTotal{1, "0.01"}) || claim.Totals["refund_pending"].Count != 0 {
		t.Fatalf("processing claim was counted as refundable: %+v", claim)
	}
	if _, err := mock.Resolve("grant-refund", settlement.Refund, ""); err != nil {
		t.Fatal(err)
	}
	reconcileFlow(t, a)
	reconcileFlow(t, a)
	final := readJSON[donationDashboard](t, request(t, a, http.MethodGet, endpoint, municipalityID, nil, 200))
	if final.UsedBudget != "0.00" || final.Totals["refunded"] != (dashboardTotal{1, "0.01"}) ||
		final.Totals["refund_pending"] != (dashboardTotal{0, "0.00"}) {
		t.Fatalf("confirmed refund did not release reserved budget: %+v", final)
	}
	txs := readJSON[struct{ Items []transaction }](t, request(t, a, http.MethodGet,
		"/donations/grant-refund/transactions", municipalityID, nil, 200)).Items
	if len(txs) != 2 || txs[1].Operation != settlement.Refund || txs[1].Status != settlement.Succeeded || txs[1].TxHash == "" {
		t.Fatalf("missing confirmed refund transaction: %+v", txs)
	}
}
