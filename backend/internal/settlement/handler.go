package settlement

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"time"
)

// Handler exposes settlement operations for the trusted grant API.
func Handler(service Service) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("PUT /v1/grants/{id}/create", func(w http.ResponseWriter, r *http.Request) {
		var input struct {
			ID        string    `json:"grant_id"`
			Funding   string    `json:"funding_wallet"`
			Recipient string    `json:"recipient_wallet"`
			Amount    string    `json:"amount_rlusd"`
			Deadline  time.Time `json:"claim_deadline_at"`
		}
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&input); err != nil || input.ID != r.PathValue("id") || decoder.Decode(new(any)) != io.EOF {
			http.Error(w, "invalid grant payload", http.StatusBadRequest)
			return
		}
		result, err := service.CreateEscrow(r.Context(), Grant{
			ID: input.ID, FundingWallet: input.Funding, RecipientWallet: input.Recipient,
			AmountRLUSD: input.Amount, ClaimDeadline: input.Deadline,
		})
		writeResult(w, result, err)
	})
	mux.HandleFunc("PUT /v1/grants/{id}/claim", func(w http.ResponseWriter, r *http.Request) {
		result, err := service.ClaimEscrow(r.Context(), r.PathValue("id"))
		writeResult(w, result, err)
	})
	mux.HandleFunc("PUT /v1/grants/{id}/refund", func(w http.ResponseWriter, r *http.Request) {
		result, err := service.RefundEscrow(r.Context(), r.PathValue("id"))
		writeResult(w, result, err)
	})
	mux.HandleFunc("GET /v1/grants/{id}/{operation}", func(w http.ResponseWriter, r *http.Request) {
		op := Operation(r.PathValue("operation"))
		switch op {
		case Create, Claim, Refund:
			result, err := service.Lookup(r.Context(), r.PathValue("id"), op)
			writeResult(w, result, err)
		default:
			http.NotFound(w, r)
		}
	})
	mux.HandleFunc("GET /v1/grants/{id}/{operation}/inspect", func(w http.ResponseWriter, r *http.Request) {
		inspector, ok := service.(Inspector)
		if !ok {
			http.Error(w, "settlement inspection unavailable", http.StatusNotImplemented)
			return
		}
		op := Operation(r.PathValue("operation"))
		switch op {
		case Create, Claim, Refund:
			w.Header().Set(inspectionHeader, "true")
			result, err := inspector.Inspect(r.Context(), r.PathValue("id"), op)
			writeResult(w, result, err)
		default:
			http.NotFound(w, r)
		}
	})
	return mux
}

func writeResult(w http.ResponseWriter, result Result, err error) {
	switch {
	case errors.Is(err, ErrNotFound):
		http.Error(w, "operation not found", http.StatusNotFound)
	case errors.Is(err, ErrInvalidGrant):
		http.Error(w, "invalid grant", http.StatusBadRequest)
	case errors.Is(err, ErrConflict):
		http.Error(w, "operation unavailable or conflicting", http.StatusConflict)
	case err != nil:
		log.Printf("settlement: %v", err)
		http.Error(w, "settlement temporarily unavailable", http.StatusServiceUnavailable)
	default:
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"escrow":  map[string]any{"owner": result.Escrow.Owner, "sequence": result.Escrow.Sequence},
			"tx_hash": result.TxHash, "status": result.Status, "failure_reason": result.FailureReason,
		})
	}
}
