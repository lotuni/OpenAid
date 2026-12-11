package settlement

import (
	"context"
	"testing"
	"time"
)

func TestMockSettlement(t *testing.T) {
	for _, scenario := range []struct {
		name               string
		expireBeforeClaim  bool
		expireWhilePending bool
	}{
		{name: "受取確定"},
		{name: "未受領の還流", expireBeforeClaim: true},
		{name: "受取処理中の期限切れ", expireWhilePending: true},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			ctx := context.Background()
			now := time.Unix(1000, 0)
			mock := NewMock(func() time.Time { return now })
			var service Service = mock
			grant := Grant{ID: "grant_001", FundingWallet: "pool", RecipientWallet: "resident", AmountRLUSD: "25.00", ClaimDeadline: now.Add(time.Minute)}
			check := func(want Status, r Result, err error) Result {
				t.Helper()
				if err != nil || r.Status != want || r.TxHash == "" || r.Escrow.Owner != "pool" || r.Escrow.Sequence == 0 {
					t.Fatalf("want %s, got %+v, error %v", want, r, err)
				}
				t.Logf("%s %s", r.TxHash, r.Status)
				return r
			}
			r, err := service.CreateEscrow(ctx, grant)
			created := check(Pending, r, err)
			if _, err := service.ClaimEscrow(ctx, grant.ID); err == nil {
				t.Fatal("accepted claim before creation confirmed")
			}
			r, err = mock.Resolve(grant.ID, Create, "")
			check(Succeeded, r, err)
			r, err = service.CreateEscrow(ctx, grant)
			if check(Succeeded, r, err).TxHash != created.TxHash {
				t.Fatal("duplicate create")
			}
			if _, err := service.RefundEscrow(ctx, grant.ID); err == nil {
				t.Fatal("accepted early refund")
			}
			if !scenario.expireBeforeClaim {
				r, err = service.ClaimEscrow(ctx, grant.ID)
				claim := check(Pending, r, err)
				r, err = service.ClaimEscrow(ctx, grant.ID)
				if check(Pending, r, err) != claim {
					t.Fatal("duplicate claim")
				}
				if !scenario.expireWhilePending {
					r, err = mock.Resolve(grant.ID, Claim, "")
					check(Succeeded, r, err)
					now = grant.ClaimDeadline
					if _, err := service.RefundEscrow(ctx, grant.ID); err == nil {
						t.Fatal("refunded claimed escrow")
					}
					return
				}
			}
			now = grant.ClaimDeadline
			if scenario.expireWhilePending {
				r, err = mock.Resolve(grant.ID, Claim, "")
				check(Failed, r, err)
			} else if _, err := service.ClaimEscrow(ctx, grant.ID); err == nil {
				t.Fatal("accepted expired claim")
			}
			r, err = service.RefundEscrow(ctx, grant.ID)
			check(Pending, r, err)
			r, err = mock.Resolve(grant.ID, Refund, "")
			refunded := check(Succeeded, r, err)
			r, err = service.Lookup(ctx, grant.ID, Refund)
			if check(Succeeded, r, err) != refunded {
				t.Fatal("lookup lost refund result")
			}
		})
	}
}
