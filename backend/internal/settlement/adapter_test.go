package settlement

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/Peersyst/xrpl-go/pkg/crypto"
	"github.com/Peersyst/xrpl-go/xrpl/wallet"
)

func TestLookupReusesSignedTransactionAfterRestart(t *testing.T) {
	signer, err := wallet.New(crypto.ED25519())
	if err != nil {
		t.Fatal(err)
	}
	recipient, err := wallet.New(crypto.ED25519())
	if err != nil {
		t.Fatal(err)
	}
	var blobs []string
	confirmed := false
	rpc := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Method string
			Params []struct {
				Blob string `json:"tx_blob"`
			}
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Error(err)
			http.Error(w, "bad JSON", 400)
			return
		}
		var result fields
		switch req.Method {
		case "ledger":
			result = fields{"validated": true, "ledger_index": 100, "ledger": fields{"close_time": uint32(time.Now().Unix() - rippleEpoch)}}
		case "account_info":
			result = fields{"validated": true, "ledger_index": 100, "account_data": fields{"Sequence": 77}}
		case "fee":
			result = fields{"drops": fields{"open_ledger_fee": "12"}}
		case "submit":
			blobs = append(blobs, req.Params[0].Blob)
			if len(blobs) == 1 {
				http.Error(w, "lost response", 503)
				return
			}
			result = fields{"engine_result": "tesSUCCESS"}
		case "tx":
			if confirmed {
				result = fields{"validated": true, "meta": fields{"TransactionResult": "tesSUCCESS"}}
			} else {
				result = fields{"error": "txnNotFound", "searched_all": false}
			}
		default:
			t.Errorf("unexpected method %s", req.Method)
		}
		_ = json.NewEncoder(w).Encode(fields{"result": result})
	}))
	defer rpc.Close()

	path := filepath.Join(t.TempDir(), "journal.json")
	open := func() *Adapter {
		t.Helper()
		a, err := NewAdapter(path, []string{signer.Seed})
		if err != nil {
			t.Fatal(err)
		}
		a.rpc = xrplRPC{url: rpc.URL, client: rpc.Client()}
		return a
	}
	grant := Grant{ID: "grant_001", FundingWallet: string(signer.GetAddress()),
		RecipientWallet: string(recipient.GetAddress()), AmountRLUSD: "1.00", ClaimDeadline: time.Now().Add(time.Minute)}
	original, err := open().CreateEscrow(t.Context(), grant)
	if err == nil || original.Status != Pending || original.TxHash == "" {
		t.Fatalf("expected durable pending submission after lost response, got %+v, %v", original, err)
	}

	adapter := open()
	inspected, err := adapter.Inspect(t.Context(), grant.ID, Create)
	if err != nil || inspected != original || len(blobs) != 1 {
		t.Fatalf("inspection must not resend an unconfirmed blob: %+v, %v, %d submissions", inspected, err, len(blobs))
	}
	retried, err := adapter.Lookup(t.Context(), grant.ID, Create)
	if err != nil || retried != original || len(blobs) != 2 || blobs[0] != blobs[1] {
		t.Fatalf("expected same signed transaction, got %+v, %v, %d submissions", retried, err, len(blobs))
	}
	confirmed = true
	final, err := adapter.Lookup(t.Context(), grant.ID, Create)
	if err != nil || final.Status != Succeeded || final.TxHash != original.TxHash || final.Escrow.Sequence != 77 {
		t.Fatalf("unexpected confirmation: %+v, %v", final, err)
	}
	changed := grant
	changed.AmountRLUSD = "2.00"
	if _, err := open().CreateEscrow(t.Context(), changed); !errors.Is(err, ErrConflict) {
		t.Fatalf("expected conflicting grant to be rejected, got %v", err)
	}
}

func TestRefundReplacementAfterProvenExpiry(t *testing.T) {
	signer, err := wallet.New(crypto.ED25519())
	if err != nil {
		t.Fatal(err)
	}
	address := string(signer.GetAddress())
	now := time.Now()
	searchedAll := false
	confirmed := false
	submissions := 0
	rpc := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct{ Method string }
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Error(err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		var result fields
		switch req.Method {
		case "ledger":
			result = fields{"validated": true, "ledger_index": 121, "ledger": fields{"close_time": uint32(now.Unix() - rippleEpoch)}}
		case "account_info":
			result = fields{"validated": true, "ledger_index": 121, "account_data": fields{"Sequence": 78}}
		case "fee":
			result = fields{"drops": fields{"open_ledger_fee": "12"}}
		case "submit":
			submissions++
			http.Error(w, "lost response", http.StatusServiceUnavailable)
			return
		case "tx":
			result = fields{"error": "txnNotFound", "searched_all": searchedAll}
			if confirmed {
				result = fields{"validated": true, "meta": fields{"TransactionResult": "tesSUCCESS"}}
			}
		default:
			t.Errorf("unexpected method %s", req.Method)
		}
		_ = json.NewEncoder(w).Encode(fields{"result": result})
	}))
	defer rpc.Close()
	path := filepath.Join(t.TempDir(), "journal.json")
	open := func() *Adapter {
		t.Helper()
		a, err := NewAdapter(path, []string{signer.Seed})
		if err != nil {
			t.Fatal(err)
		}
		a.rpc = xrplRPC{url: rpc.URL, client: rpc.Client()}
		return a
	}
	const id = "expired-refund"
	ref := EscrowRef{Owner: address, Sequence: 77}
	old := attempt{Result: Result{Escrow: ref, TxHash: "original", Status: Pending},
		Signer: address, FirstLedger: 101, LastLedger: 120}
	entry := grantRecord{Grant: Grant{ID: id, FundingWallet: address, ClaimDeadline: now.Add(-time.Minute)},
		Operations: map[Operation]attempt{Create: {Result: Result{Escrow: ref, Status: Succeeded}}}}
	a := open()
	if err := a.save(entry, Refund, old); err != nil {
		t.Fatal(err)
	}
	if got, err := a.RefundEscrow(t.Context(), id); err == nil || got != old.Result || submissions != 0 {
		t.Fatalf("incomplete history must block replacement: %+v, %v, %d submissions", got, err, submissions)
	}
	searchedAll = true
	got, err := a.Lookup(t.Context(), id, Refund)
	if err != nil || !got.CanRetryRefund() || submissions != 0 {
		t.Fatalf("lookup must record proven expiry without replacing the transaction: %+v, %v", got, err)
	}
	replacement, err := open().RefundEscrow(t.Context(), id)
	if err == nil || replacement.Status != Pending || replacement.TxHash == old.Result.TxHash || submissions != 1 {
		t.Fatalf("expected a durable replacement with a lost submit response: %+v, %v", replacement, err)
	}
	confirmed = true
	final, err := open().RefundEscrow(t.Context(), id)
	if err != nil || final.Status != Succeeded || final.TxHash != replacement.TxHash || submissions != 1 {
		t.Fatalf("restart must confirm the replacement without signing again: %+v, %v", final, err)
	}
	old.Result.Status, old.Result.FailureReason = Failed, "tecNO_TARGET"
	a = open()
	if err := a.save(entry, Refund, old); err != nil {
		t.Fatal(err)
	}
	failed, err := a.RefundEscrow(t.Context(), id)
	if err != nil || failed != old.Result || submissions != 1 {
		t.Fatalf("a validated failure must remain available for investigation: %+v, %v", failed, err)
	}
}
