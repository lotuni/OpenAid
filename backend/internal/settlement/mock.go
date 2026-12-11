package settlement

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/kasa-kasa-kasa/ft_xrpl2026/backend/internal/statefile"
)

var _ Service = (*Mock)(nil)

var amountPattern = regexp.MustCompile(`^[0-9]+(\.[0-9]+)?$`)

type mockGrant struct {
	Input   Grant
	Results map[Operation]Result
}

// Mock keeps results in memory. Use Resolve to simulate ledger finality.
type Mock struct {
	mu       sync.Mutex
	now      func() time.Time
	grants   map[string]*mockGrant
	sequence uint32
	path     string
}

// NewMock accepts a clock so callers can exercise expiry without sleeping.
func NewMock(now func() time.Time) *Mock {
	return &Mock{now: now, grants: make(map[string]*mockGrant)}
}

type mockSnapshot struct {
	Grants   map[string]*mockGrant
	Sequence uint32
}

// NewPersistentMock keeps the same simulated transactions across API restarts.
func NewPersistentMock(now func() time.Time, path string) (*Mock, error) {
	m := NewMock(now)
	snapshot := mockSnapshot{Grants: m.grants}
	if err := statefile.Load(path, &snapshot); err != nil {
		return nil, err
	}
	m.grants, m.sequence, m.path = snapshot.Grants, snapshot.Sequence, path
	return m, nil
}

func (m *Mock) save() error {
	return statefile.Save(m.path, mockSnapshot{Grants: m.grants, Sequence: m.sequence})
}

func (m *Mock) CreateEscrow(ctx context.Context, g Grant) (Result, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return Result{}, err
	}
	g.ClaimDeadline = g.ClaimDeadline.UTC()
	if existing := m.grants[g.ID]; existing != nil {
		if existing.Input != g {
			return Result{}, errors.New("grant ID already used for different terms")
		}
		return existing.Results[Create], nil
	}
	if g.ID == "" || g.FundingWallet == "" || g.RecipientWallet == "" ||
		!amountPattern.MatchString(g.AmountRLUSD) || strings.Trim(g.AmountRLUSD, "0.") == "" ||
		!m.now().Before(g.ClaimDeadline) {
		return Result{}, errors.New("invalid grant terms")
	}
	m.sequence++
	result := Result{Escrow: EscrowRef{Owner: g.FundingWallet, Sequence: m.sequence}, TxHash: fmt.Sprintf("mock-create-%d", m.sequence), Status: Pending}
	m.grants[g.ID] = &mockGrant{Input: g, Results: map[Operation]Result{Create: result}}
	if err := m.save(); err != nil {
		delete(m.grants, g.ID)
		m.sequence--
		return Result{}, err
	}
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
	if g == nil || g.Results[Create].Status != Succeeded {
		return Result{}, errors.New("escrow creation is not confirmed")
	}
	if prior, ok := g.Results[op]; ok {
		return prior, nil
	}
	other := Claim
	if op == Claim {
		other = Refund
	}
	if prior, ok := g.Results[other]; ok && prior.Status != Failed {
		return Result{}, errors.New("escrow already has a pending or successful release")
	}
	expired := !m.now().Before(g.Input.ClaimDeadline)
	if (op == Claim && expired) || (op == Refund && !expired) {
		return Result{}, errors.New("operation outside permitted time window")
	}
	ref := g.Results[Create].Escrow
	result := Result{Escrow: ref, TxHash: fmt.Sprintf("mock-%s-%d", op, ref.Sequence), Status: Pending}
	g.Results[op] = result
	if err := m.save(); err != nil {
		delete(g.Results, op)
		return Result{}, err
	}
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

func (m *Mock) Inspect(ctx context.Context, id string, op Operation) (Result, error) {
	return m.Lookup(ctx, id, op)
}

func (m *Mock) lookup(id string, op Operation) (Result, error) {
	if g := m.grants[id]; g != nil {
		if result, ok := g.Results[op]; ok {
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
	if op == Claim && !m.now().Before(g.Input.ClaimDeadline) && failureReason == "" {
		failureReason = "claim expired before validation"
	}
	original := result
	result.Status = Succeeded
	if failureReason != "" {
		result.Status = Failed
		result.FailureReason = failureReason
	}
	g.Results[op] = result
	if err := m.save(); err != nil {
		g.Results[op] = original
		return Result{}, err
	}
	return result, nil
}
