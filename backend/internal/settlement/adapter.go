package settlement

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"maps"
	"regexp"
	"strings"
	"sync"
	"time"

	addresscodec "github.com/Peersyst/xrpl-go/address-codec"
	"github.com/Peersyst/xrpl-go/xrpl/wallet"
	"github.com/kasa-kasa-kasa/ft_xrpl2026/backend/internal/statefile"
)

var (
	ErrInvalidGrant = errors.New("invalid escrow grant")
	ErrConflict     = errors.New("escrow operation cannot start yet or conflicts with the stored grant")
	decimalAmount   = regexp.MustCompile(`^(0|[1-9][0-9]{0,15})(\.[0-9]{1,2})?$`)
)

type attempt struct {
	Result      Result
	Blob        string
	Signer      string
	FirstLedger uint32
	LastLedger  uint32
}

type grantRecord struct {
	Grant      Grant
	Preimage   []byte
	Operations map[Operation]attempt
}

// Adapter implements the Testnet settlement contract using dedicated funding wallets.
type Adapter struct {
	mu      sync.Mutex
	path    string
	rpc     xrplRPC
	wallets map[string]*wallet.Wallet
	grants  map[string]grantRecord
	now     func() time.Time
}

var _ Service = (*Adapter)(nil)

// NewAdapter opens a journal dedicated to one adapter process.
func NewAdapter(path string, seeds []string) (*Adapter, error) {
	if path == "" {
		return nil, fmt.Errorf("settlement state is required")
	}
	wallets, err := fundingWallets(seeds)
	if err != nil {
		return nil, err
	}
	a := &Adapter{
		path:    path,
		rpc:     defaultTestnetRPC(),
		wallets: wallets,
		grants:  make(map[string]grantRecord),
		now:     time.Now,
	}
	if err := statefile.Load(path, &a.grants); err != nil {
		return nil, fmt.Errorf("load settlement state: %w", err)
	}
	if a.grants == nil {
		return nil, fmt.Errorf("invalid null settlement state")
	}
	return a, nil
}

func fundingWallets(seeds []string) (map[string]*wallet.Wallet, error) {
	if len(seeds) == 0 {
		return nil, fmt.Errorf("at least one Testnet funding seed is required")
	}
	wallets := make(map[string]*wallet.Wallet, len(seeds))
	for i, seed := range seeds {
		w, err := wallet.FromSecret(seed)
		if err != nil {
			return nil, fmt.Errorf("invalid Testnet funding seed at index %d", i)
		}
		wallets[string(w.GetAddress())] = &w
	}
	return wallets, nil
}

func (a *Adapter) CreateEscrow(ctx context.Context, grant Grant) (Result, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if entry, ok := a.grants[grant.ID]; ok {
		old := entry.Grant
		if old.FundingWallet != grant.FundingWallet || old.RecipientWallet != grant.RecipientWallet ||
			old.AmountRLUSD != grant.AmountRLUSD || !old.ClaimDeadline.Equal(grant.ClaimDeadline) {
			return Result{}, ErrConflict
		}
		return a.lookup(ctx, grant.ID, Create, true)
	}
	signer := a.wallets[grant.FundingWallet]
	digits := strings.Trim(strings.ReplaceAll(grant.AmountRLUSD, ".", ""), "0")
	deadline := ledgerDeadline(grant.ClaimDeadline)
	if grant.ID == "" || signer == nil || !addresscodec.IsValidClassicAddress(grant.RecipientWallet) ||
		grant.FundingWallet == grant.RecipientWallet || !decimalAmount.MatchString(grant.AmountRLUSD) ||
		len(digits) == 0 || len(digits) > 16 || deadline <= 0 || deadline > (1<<32)-1 ||
		!a.now().Before(grant.ClaimDeadline) {
		return Result{}, ErrInvalidGrant
	}
	entry := grantRecord{Grant: grant, Preimage: make([]byte, 32), Operations: make(map[Operation]attempt)}
	if _, err := rand.Read(entry.Preimage); err != nil {
		return Result{}, err
	}
	tx := fields{"TransactionType": "EscrowCreate", "Destination": grant.RecipientWallet,
		"Amount":    fields{"currency": rlusdCurrency, "issuer": rlusdIssuer, "value": grant.AmountRLUSD},
		"Condition": escrowCondition(entry.Preimage), "CancelAfter": uint32(deadline)}
	return a.start(ctx, entry, Create, tx, EscrowRef{})
}

func (a *Adapter) ClaimEscrow(ctx context.Context, id string) (Result, error) {
	return a.closeEscrow(ctx, id, Claim)
}

func (a *Adapter) RefundEscrow(ctx context.Context, id string) (Result, error) {
	return a.closeEscrow(ctx, id, Refund)
}

func (a *Adapter) closeEscrow(ctx context.Context, id string, op Operation) (Result, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	entry, ok := a.grants[id]
	if !ok {
		return Result{}, ErrNotFound
	}
	if prior, ok := entry.Operations[op]; ok && (op != Refund || !prior.Result.CanRetryRefund()) {
		return a.lookup(ctx, id, op, true)
	}
	created := entry.Operations[Create].Result
	if created.Status != Succeeded {
		return Result{}, ErrConflict
	}
	claim := entry.Operations[Claim].Result.Status
	if op == Refund && (claim == Pending || claim == Succeeded) {
		return Result{}, ErrConflict
	}
	if op == Claim && (!a.now().Before(entry.Grant.ClaimDeadline) || entry.Operations[Refund].Result.Status != "") {
		return Result{}, ErrConflict
	}
	tx := fields{"Owner": created.Escrow.Owner, "OfferSequence": created.Escrow.Sequence}
	if op == Claim {
		tx["TransactionType"] = "EscrowFinish"
		tx["Condition"] = escrowCondition(entry.Preimage)
		// DER encoding of a 32-byte PREIMAGE-SHA-256 fulfillment.
		tx["Fulfillment"] = "A0228020" + hexUpper(entry.Preimage)
	} else {
		tx["TransactionType"] = "EscrowCancel"
	}
	return a.start(ctx, entry, op, tx, created.Escrow)
}

func (a *Adapter) start(ctx context.Context, entry grantRecord, op Operation, tx fields, ref EscrowRef) (Result, error) {
	address := entry.Grant.FundingWallet
	signer := a.wallets[address]
	if signer == nil {
		return Result{}, fmt.Errorf("funding wallet %s is not configured", address)
	}
	for _, existing := range a.grants {
		for _, p := range existing.Operations {
			if p.Signer == address && p.Result.Status == Pending {
				return Result{}, ErrConflict
			}
		}
	}
	l, err := a.rpc.validatedLedger(ctx)
	if err != nil {
		return Result{}, err
	}
	deadline := ledgerDeadline(entry.Grant.ClaimDeadline)
	if (op == Refund && int64(l.Close.Time) <= deadline) ||
		(op != Refund && (int64(l.Close.Time) >= deadline || !a.now().Before(entry.Grant.ClaimDeadline))) {
		return Result{}, ErrConflict
	}
	signed, err := a.rpc.sign(ctx, signer, tx, l, op, ref)
	if err != nil {
		return Result{}, err
	}
	if err := a.save(entry, op, signed); err != nil {
		return Result{}, err
	}
	// A failed or lost submit response leaves the same signed blob durable.
	if err := a.rpc.submit(ctx, signed.Blob); err != nil {
		return signed.Result, err
	}
	return signed.Result, nil
}

func (a *Adapter) Lookup(ctx context.Context, id string, op Operation) (Result, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.lookup(ctx, id, op, true)
}

func (a *Adapter) Inspect(ctx context.Context, id string, op Operation) (Result, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.lookup(ctx, id, op, false)
}

func (a *Adapter) lookup(ctx context.Context, id string, op Operation, resubmit bool) (Result, error) {
	entry := a.grants[id]
	p, ok := entry.Operations[op]
	if !ok {
		return Result{}, ErrNotFound
	}
	if p.Result.Status != Pending {
		return p.Result, nil
	}
	result, err := a.rpc.reconcile(ctx, p, resubmit)
	if err != nil {
		return p.Result, err
	}
	if result.Status == Pending {
		return result, nil
	}
	p.Result, p.Blob = result, ""
	if err := a.save(entry, op, p); err != nil {
		return Result{}, err
	}
	return result, nil
}

func (a *Adapter) save(entry grantRecord, op Operation, p attempt) error {
	entry.Operations = maps.Clone(entry.Operations)
	entry.Operations[op] = p
	snapshot := maps.Clone(a.grants)
	snapshot[entry.Grant.ID] = entry
	if err := statefile.Save(a.path, snapshot); err != nil {
		return fmt.Errorf("save settlement state: %w", err)
	}
	a.grants = snapshot
	return nil
}
