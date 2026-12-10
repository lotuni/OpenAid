package settlement

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"sync"
	"time"
)

var _ Service = (*Mock)(nil)

var amountPattern = regexp.MustCompile(`^[0-9]+(\.[0-9]+)?$`)

type mockGrant struct {
	input   Grant
	results map[Operation]Result
}

// Mock keeps results in memory. Use Resolve to simulate ledger finality.
type Mock struct {
	mu       sync.Mutex
	now      func() time.Time
	grants   map[string]*mockGrant
	sequence uint32
}

// NewMock accepts a clock so callers can exercise expiry without sleeping.
func NewMock(now func() time.Time) *Mock {
	return &Mock{now: now, grants: make(map[string]*mockGrant)}
}

func (m *Mock) CreateEscrow(ctx context.Context, g Grant) (Result, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return Result{}, err
	}
	g.ClaimDeadline = g.ClaimDeadline.UTC()
	if existing := m.grants[g.ID]; existing != nil {
		if existing.input != g {
			return Result{}, errors.New("grant ID already used for different terms")
		}
		return existing.results[Create], nil
	}
	if g.ID == "" || g.FundingWallet == "" || g.RecipientWallet == "" ||
		!amountPattern.MatchString(g.AmountRLUSD) || strings.Trim(g.AmountRLUSD, "0.") == "" ||
		!m.now().Before(g.ClaimDeadline) {
		return Result{}, errors.New("invalid grant terms")
	}
	m.sequence++
	result := Result{Escrow: EscrowRef{Owner: g.FundingWallet, Sequence: m.sequence}, TxHash: fmt.Sprintf("mock-create-%d", m.sequence), Status: Pending}
	m.grants[g.ID] = &mockGrant{input: g, results: map[Operation]Result{Create: result}}
	return result, nil
}

func (m *Mock) ClaimEscrow(ctx context.Context, id string) (Result, error) {
	return m.release(ctx, id, Claim)
}

func (m *Mock) RefundEscrow(ctx context.Context, id string) (Result, error) {
	return m.release(ctx, id, Refund)
}

func (m *Mock) release(ctx context.Context, id string, op Operation) (Result, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return Result{}, err
	}
	g := m.grants[id]
	if g == nil || g.results[Create].Status != Succeeded {
		return Result{}, errors.New("escrow creation is not confirmed")
	}
	if prior, ok := g.results[op]; ok {
		return prior, nil
	}
	other := Claim
	if op == Claim {
		other = Refund
	}
	if prior, ok := g.results[other]; ok && prior.Status != Failed {
		return Result{}, errors.New("escrow already has a pending or successful release")
	}
	expired := !m.now().Before(g.input.ClaimDeadline)
	if (op == Claim && expired) || (op == Refund && !expired) {
		return Result{}, errors.New("operation outside permitted time window")
	}
	ref := g.results[Create].Escrow
	result := Result{Escrow: ref, TxHash: fmt.Sprintf("mock-%s-%d", op, ref.Sequence), Status: Pending}
	g.results[op] = result
	return result, nil
}

func (m *Mock) Lookup(ctx context.Context, id string, op Operation) (Result, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return Result{}, err
	}
	return m.lookup(id, op)
}

func (m *Mock) lookup(id string, op Operation) (Result, error) {
	if g := m.grants[id]; g != nil {
		if result, ok := g.results[op]; ok {
			return result, nil
		}
	}
	return Result{}, ErrNotFound
}

// Resolve simulates validation now. An empty failure reason simulates success.
func (m *Mock) Resolve(id string, op Operation, failureReason string) (Result, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	result, err := m.lookup(id, op)
	if err != nil || result.Status != Pending {
		return result, err
	}
	g := m.grants[id]
	if op == Claim && !m.now().Before(g.input.ClaimDeadline) && failureReason == "" {
		failureReason = "claim expired before validation"
	}
	result.Status = Succeeded
	if failureReason != "" {
		result.Status = Failed
		result.FailureReason = failureReason
	}
	g.results[op] = result
	return result, nil
}
