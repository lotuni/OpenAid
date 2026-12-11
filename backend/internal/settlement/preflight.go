package settlement

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"slices"
	"strconv"
	"strings"

	"github.com/Peersyst/xrpl-go/xrpl/wallet"
)

const (
	tokenEscrowAmendment  = "138B968F25822EFBF54C00F97031221C47B1EAB8321D93C7C2AEAF85F04EC5DF"
	allowTrustLineLocking = 0x40000000
	requireAuthorization  = 0x00040000
	disableMaster         = 0x00100000
)

// FundingCheck describes the configured RLUSD budget for one donor.
type FundingCheck struct {
	Wallet string
	Budget string
}

// CheckTestnet reads ledger readiness using the same endpoint, issuer, and
// funding signers as the adapter. It never signs or submits transactions.
func CheckTestnet(ctx context.Context, out io.Writer, seeds []string, funding []FundingCheck, recipients []string) error {
	signers, err := fundingWallets(seeds)
	if err != nil {
		return err
	}
	return defaultTestnetRPC().checkTestnet(ctx, out, signers, funding, recipients)
}

type reserves struct {
	Index     uint32 `json:"seq"`
	Base      uint32 `json:"reserve_base"`
	Increment uint32 `json:"reserve_inc"`
}

func (r xrplRPC) reserves(ctx context.Context) (reserves, error) {
	var info struct {
		Error string
		State struct {
			Validated reserves `json:"validated_ledger"`
		}
	}
	if err := r.call(ctx, "server_state", fields{}, &info); err != nil {
		return reserves{}, err
	}
	state := info.State.Validated
	if info.Error != "" || state.Index == 0 || state.Base == 0 || state.Increment == 0 {
		return reserves{}, fmt.Errorf("XRPL validated reserve settings unavailable: %s", info.Error)
	}
	return state, nil
}

func (r xrplRPC) checkTestnet(ctx context.Context, out io.Writer, signers map[string]*wallet.Wallet, funding []FundingCheck, recipients []string) error {
	var feature struct {
		Error       string
		TokenEscrow struct{ Enabled bool } `json:"138B968F25822EFBF54C00F97031221C47B1EAB8321D93C7C2AEAF85F04EC5DF"`
	}
	if err := r.call(ctx, "feature", fields{"feature": tokenEscrowAmendment}, &feature); err != nil {
		return err
	}
	if feature.Error != "" || !feature.TokenEscrow.Enabled {
		return fmt.Errorf("TokenEscrow is not confirmed enabled on Testnet: %s", feature.Error)
	}
	state, err := r.reserves(ctx)
	if err != nil {
		return err
	}
	issuer, err := r.accountInfo(ctx, rlusdIssuer, state.Index)
	if err != nil {
		return err
	}
	if issuer.Flags&allowTrustLineLocking == 0 {
		return fmt.Errorf("RLUSD issuer %s does not allow trust line locking", rlusdIssuer)
	}
	fee, err := r.openFee(ctx)
	if err != nil {
		return err
	}
	if fee*claimFeeMultiplier > maxFeeDrops {
		return fmt.Errorf("current open ledger fee exceeds the adapter's claim fee cap")
	}
	fmt.Fprintf(out, "Testnet ledger=%d TokenEscrow=enabled issuer=%s allowTrustLineLocking=true\n", state.Index, rlusdIssuer)

	budgets := make(map[string]*big.Rat)
	accounts := make(map[string]struct{})
	for _, f := range funding {
		amount, ok := new(big.Rat).SetString(f.Budget)
		if !ok || amount.Sign() <= 0 {
			return fmt.Errorf("invalid RLUSD budget for %s", f.Wallet)
		}
		if budgets[f.Wallet] == nil {
			budgets[f.Wallet] = new(big.Rat)
		}
		budgets[f.Wallet].Add(budgets[f.Wallet], amount)
		accounts[f.Wallet] = struct{}{}
	}
	for _, address := range recipients {
		accounts[address] = struct{}{}
	}
	var issues error
	addresses := make([]string, 0, len(accounts))
	for address := range accounts {
		addresses = append(addresses, address)
	}
	slices.Sort(addresses)
	for _, address := range addresses {
		err := r.checkWallet(ctx, out, address, state, issuer.Flags&requireAuthorization != 0, fee, budgets[address], signers[address] != nil, slices.Contains(recipients, address))
		if err != nil {
			issues = errors.Join(issues, fmt.Errorf("%s: %w", address, err))
		}
	}
	return issues
}

type trustLine struct {
	Account        string
	Currency       string
	Balance        string
	Limit          string
	PeerAuthorized bool `json:"peer_authorized"`
}

func (r xrplRPC) rlusdLine(ctx context.Context, address string, index uint32) (trustLine, error) {
	params := fields{"account": address, "peer": rlusdIssuer, "ledger_index": index}
	for {
		var result struct {
			Error     string
			Validated bool
			Index     uint32 `json:"ledger_index"`
			Marker    json.RawMessage
			Lines     []trustLine
		}
		if err := r.call(ctx, "account_lines", params, &result); err != nil {
			return trustLine{}, err
		}
		if !result.Validated || result.Index != index || result.Error != "" {
			return trustLine{}, fmt.Errorf("could not verify trust lines at validated ledger %d: %s", index, result.Error)
		}
		for _, line := range result.Lines {
			if line.Account == rlusdIssuer && strings.EqualFold(line.Currency, rlusdCurrency) {
				return line, nil
			}
		}
		if len(result.Marker) == 0 || string(result.Marker) == "null" {
			return trustLine{}, fmt.Errorf("official RLUSD trust line is missing")
		}
		params["marker"] = result.Marker
	}
}

func (r xrplRPC) checkWallet(ctx context.Context, out io.Writer, address string, state reserves, requiresAuth bool, fee uint64, budget *big.Rat, hasSigner, isRecipient bool) error {
	account, err := r.accountInfo(ctx, address, state.Index)
	if err != nil {
		return err
	}
	drops, err := strconv.ParseUint(account.Balance, 10, 64)
	if err != nil {
		return fmt.Errorf("invalid XRP balance returned by XRPL")
	}
	var issues error
	if budget != nil {
		if !hasSigner {
			issues = errors.Join(issues, fmt.Errorf("no configured funding seed matches this wallet"))
		}
		if account.Flags&disableMaster != 0 {
			issues = errors.Join(issues, fmt.Errorf("funding wallet master key is disabled"))
		}
		minimum := uint64(state.Base) + (uint64(account.OwnerCount)+1)*uint64(state.Increment) + (1+claimFeeMultiplier)*fee
		if drops < minimum {
			issues = errors.Join(issues, fmt.Errorf("XRP balance %s; need at least %s XRP for one new escrow and its fees", xrp(drops), xrp(minimum)))
		}
	}
	line, err := r.rlusdLine(ctx, address, state.Index)
	if err != nil {
		return errors.Join(issues, err)
	}
	balance, ok := new(big.Rat).SetString(line.Balance)
	if !ok {
		return errors.Join(issues, fmt.Errorf("invalid RLUSD balance returned by XRPL"))
	}
	if requiresAuth && !line.PeerAuthorized {
		issues = errors.Join(issues, fmt.Errorf("RLUSD trust line is not authorized by the issuer"))
	}
	if budget != nil && balance.Cmp(budget) < 0 {
		issues = errors.Join(issues, fmt.Errorf("RLUSD balance %s; configured budgets require %s RLUSD", line.Balance, budget.FloatString(2)))
	}
	if isRecipient {
		limit, ok := new(big.Rat).SetString(line.Limit)
		minimum := new(big.Rat).Add(balance, big.NewRat(1, 100))
		if !ok || limit.Cmp(minimum) < 0 {
			issues = errors.Join(issues, fmt.Errorf("RLUSD trust line has less than 0.01 RLUSD of receiving capacity (balance %s, limit %s)", line.Balance, line.Limit))
		}
	}
	fmt.Fprintf(out, "wallet=%s XRP=%s RLUSD=%s trustline_limit=%s\n", address, xrp(drops), line.Balance, line.Limit)
	return issues
}

func xrp(drops uint64) string { return fmt.Sprintf("%d.%06d", drops/1_000_000, drops%1_000_000) }
