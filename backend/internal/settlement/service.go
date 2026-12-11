// Package settlement defines the handoff between the grant API and the XRPL adapter.
package settlement

import (
	"context"
	"errors"
	"time"
)

// ErrNotFound means no recorded operation matches the lookup key.
var ErrNotFound = errors.New("settlement operation not found")

type Grant struct {
	ID              string // Assigned by the grant API, unique across funding sources.
	FundingWallet   string
	RecipientWallet string
	AmountRLUSD     string    // Positive decimal string, for example "25.00".
	ClaimDeadline   time.Time // Exclusive.
}

type Operation string

const (
	Create Operation = "create"
	Claim  Operation = "claim"
	Refund Operation = "refund"
)

type Status string

const (
	Pending   Status = "pending"
	Succeeded Status = "succeeded"
	Failed    Status = "failed"
)

// EscrowRef identifies the escrow using its creator and EscrowCreate sequence.
type EscrowRef struct {
	Owner    string
	Sequence uint32
}

type Result struct {
	Escrow        EscrowRef
	TxHash        string // Hash for this operation.
	Status        Status
	FailureReason string // Set for a confirmed failure.
}

const ledgerWindowExpired = "last_ledger_sequence_expired"

// CanRetryRefund reports whether validated ledger history proves the
// cancellation expired without being applied.
func (r Result) CanRetryRefund() bool {
	return r.Status == Failed && r.FailureReason == ledgerWindowExpired
}

// Service treats (grant ID, operation) as an idempotency key. Repeating the
// same request returns its recorded result, except that RefundEscrow can sign a
// replacement after an expired cancellation is proven absent. A different
// payload for an existing grant ID is an error. Claim and Refund require a
// confirmed creation.
// After a transport error, reconcile via Lookup before resubmitting.
// Succeeded means the ledger confirmed success, not merely submission.
type Service interface {
	CreateEscrow(context.Context, Grant) (Result, error)
	ClaimEscrow(ctx context.Context, grantID string) (Result, error)
	RefundEscrow(ctx context.Context, grantID string) (Result, error)
	Lookup(ctx context.Context, grantID string, op Operation) (Result, error)
}

// Inspector reconciles a recorded transaction without sending its signed blob.
type Inspector interface {
	Inspect(ctx context.Context, grantID string, op Operation) (Result, error)
}
