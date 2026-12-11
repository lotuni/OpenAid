package api

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/kasa-kasa-kasa/ft_xrpl2026/backend/internal/settlement"
)

func TestLegacyEmergencyGrantRecovery(t *testing.T) {
	for _, tc := range []struct {
		name, status               string
		create, claim, settleClaim bool
	}{
		{name: "never submitted", status: creating},
		{name: "create pending at upgrade", status: creating, create: true},
		{name: "funds already held", status: claimable, create: true},
		{name: "accepted before upgrade but not submitted", status: processing, create: true},
		{name: "claim submitted and fails", status: processing, create: true, claim: true},
		{name: "claim submitted and succeeds", status: processing, create: true, claim: true, settleClaim: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			at := time.Date(2026, 12, 11, 1, 0, 0, 0, time.UTC)
			clock := func() time.Time { return at }
			deadline := at.Add(time.Minute)
			mock := settlement.NewMock(clock)
			server := httptest.NewServer(settlement.Handler(mock))
			t.Cleanup(server.Close)
			client, err := settlement.NewHTTPClient(server.URL, "")
			if err != nil {
				t.Fatal(err)
			}
			ctx := t.Context()
			path := filepath.Join(t.TempDir(), "legacy.json")
			a, err := newTestAPI(clock, client, path)
			if err != nil {
				t.Fatal(err)
			}
			const id = "legacy-grant"
			terms := settlement.Grant{ID: id, FundingWallet: "demo-owner", RecipientWallet: "demo-resident-b", AmountRLUSD: "25.00", ClaimDeadline: deadline}
			results := make(operationStatuses)
			if tc.create {
				result, err := mock.CreateEscrow(ctx, terms)
				if err != nil {
					t.Fatal(err)
				}
				if tc.status != creating {
					result, err = mock.Resolve(id, settlement.Create, "")
					if err != nil {
						t.Fatal(err)
					}
				}
				results[settlement.Create] = result.Status
			}
			if tc.claim {
				if _, err := mock.ClaimEscrow(ctx, id); err != nil {
					t.Fatal(err)
				}
			}
			if err := a.change(func() {
				a.data.Donations[emergencyFloodDonationID] = donation{ID: emergencyFloodDonationID, DonationRequest: DonationRequest{
					ProjectID: "project", DonorID: poolID, Budget: "25.00", OpensAt: at, ClosesAt: deadline,
					Policies: []policy{{GrantAmount: "25.00"}},
				}}
				a.data.Assessments[emergencyFloodDisasterID] = map[string]assessment{"resident-b": {DamageLevel: 0}}
				a.data.Allocations = append(a.data.Allocations, &allocation{
					Grant:      Grant{ID: id, DonationID: emergencyFloodDonationID, Amount: "25.00", Status: tc.status, ClaimDeadline: deadline},
					ResidentID: "resident-b", Terms: terms, Results: results,
				})
			}); err != nil {
				t.Fatal(err)
			}
			a, err = newTestAPI(clock, client, path)
			if err != nil {
				t.Fatal(err)
			}

			if tc.status == claimable || tc.status == processing {
				request(t, a, http.MethodPost, "/accept", "resident-b", map[string]string{"grant_id": id}, http.StatusConflict)
			}
			reconcileFlow(t, a)
			if !tc.create {
				if _, err := mock.Lookup(ctx, id, settlement.Create); !errors.Is(err, settlement.ErrNotFound) || a.data.Allocations[0].Status != failed {
					t.Fatalf("unsubmitted create was not stopped: %v / %s", err, a.data.Allocations[0].Status)
				}
			} else if tc.status == creating {
				if a.data.Allocations[0].Status != creating {
					t.Fatal("unresolved creation should stay pending")
				}
				if _, err := mock.Resolve(id, settlement.Create, ""); err != nil {
					t.Fatal(err)
				}
				reconcileFlow(t, a)
				a.mu.Lock()
				status := a.data.Allocations[0].Status
				a.mu.Unlock()
				if status != failed {
					t.Fatalf("confirmed ineligible creation became %s", status)
				}
			}
			if !tc.claim {
				if _, err := mock.Lookup(ctx, id, settlement.Claim); !errors.Is(err, settlement.ErrNotFound) {
					t.Fatalf("blocked claim was submitted: %v", err)
				}
			}
			if _, err := mock.Lookup(ctx, id, settlement.Refund); !errors.Is(err, settlement.ErrNotFound) {
				t.Fatalf("refund before deadline: %v", err)
			}
			if tc.settleClaim {
				if _, err := mock.Resolve(id, settlement.Claim, ""); err != nil {
					t.Fatal(err)
				}
			}
			at = deadline
			reconcileFlow(t, a)
			if tc.claim && !tc.settleClaim {
				if _, err := mock.Lookup(ctx, id, settlement.Refund); !errors.Is(err, settlement.ErrNotFound) {
					t.Fatalf("refund raced with pending claim: %v", err)
				}
				if _, err := mock.Resolve(id, settlement.Claim, "claim failed on ledger"); err != nil {
					t.Fatal(err)
				}
				reconcileFlow(t, a)
				reconcileFlow(t, a)
			}
			result, err := mock.Lookup(ctx, id, settlement.Refund)
			switch {
			case tc.settleClaim:
				if !errors.Is(err, settlement.ErrNotFound) || a.data.Allocations[0].Status != received {
					t.Fatalf("confirmed claim must not be refunded: %v", err)
				}
			case !tc.create:
				if !errors.Is(err, settlement.ErrNotFound) {
					t.Fatalf("refund without escrow: %v", err)
				}
			default:
				if err != nil || result.Status != settlement.Pending || !usesBudget(a.data.Allocations[0]) {
					t.Fatalf("expected pending refund with reserved budget: %+v, %v", result, err)
				}
				if _, err := mock.Resolve(id, settlement.Refund, ""); err != nil {
					t.Fatal(err)
				}
				reconcileFlow(t, a)
				if usesBudget(a.data.Allocations[0]) {
					t.Fatal("confirmed refund did not free reserved budget")
				}
			}
		})
	}
}
