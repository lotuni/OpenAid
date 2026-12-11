package settlement

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (run roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return run(req)
}

func TestHTTPClientSettlementContract(t *testing.T) {
	client, err := NewHTTPClient("https://adapter.example/settlement", "test-token")
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	deadline := time.Date(2026, 12, 11, 1, 0, 0, 0, time.UTC)
	grant := Grant{
		ID: "grant_A", FundingWallet: "funding", RecipientWallet: "recipient",
		AmountRLUSD: "25.00", ClaimDeadline: deadline,
	}
	steps := 0
	client.client.Transport = roundTripFunc(func(req *http.Request) (*http.Response, error) {
		if req.Header.Get("Authorization") != "Bearer test-token" {
			t.Fatal("missing adapter authorization")
		}
		base := "/settlement/v1/grants/grant_A/"
		code := http.StatusOK
		body := `{"escrow":{"owner":"funding","sequence":123},"tx_hash":"hash","status":"succeeded"}`
		switch steps {
		case 0:
			if req.Method != http.MethodGet || req.URL.Path != base+"create" {
				t.Fatalf("unexpected lookup: %s %s", req.Method, req.URL.Path)
			}
			code, body = http.StatusNotFound, ""
		case 1:
			if req.Method != http.MethodPut || req.URL.Path != base+"create" {
				t.Fatalf("unexpected create: %s %s", req.Method, req.URL.Path)
			}
			var values map[string]string
			if err := json.NewDecoder(req.Body).Decode(&values); err != nil {
				t.Fatal(err)
			}
			if values["grant_id"] != grant.ID || values["funding_wallet"] != grant.FundingWallet ||
				values["recipient_wallet"] != grant.RecipientWallet || values["amount_rlusd"] != grant.AmountRLUSD ||
				values["claim_deadline_at"] != deadline.Format(time.RFC3339) {
				t.Fatalf("create parameters = %v", values)
			}
		case 2, 3:
			expected := []string{"claim", "refund"}[steps-2]
			if req.Method != http.MethodPut || req.URL.Path != base+expected || req.ContentLength != 0 {
				t.Fatalf("unexpected release: %s %s", req.Method, req.URL.Path)
			}
		default:
			t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
		}
		steps++
		return &http.Response{StatusCode: code, Body: io.NopCloser(strings.NewReader(body))}, nil
	})
	if _, err := client.Lookup(ctx, grant.ID, Create); !errors.Is(err, ErrNotFound) {
		t.Fatalf("lookup returned %v", err)
	}
	result, err := client.CreateEscrow(ctx, grant)
	if err != nil || result.Status != Succeeded || result.TxHash != "hash" || result.Escrow.Sequence != 123 {
		t.Fatalf("invalid create result: %+v %v", result, err)
	}
	if _, err := client.ClaimEscrow(ctx, grant.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := client.RefundEscrow(ctx, grant.ID); err != nil {
		t.Fatal(err)
	}
	if steps != 4 {
		t.Fatalf("expected 4 requests, got %d", steps)
	}
}
