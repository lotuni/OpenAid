package settlement

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/Peersyst/xrpl-go/xrpl/wallet"
)

const (
	testnetRPC    = "https://testnet.xrpl-labs.com/"
	rlusdIssuer   = "rpcFL7MzZvGYFCihoUx9nrhhgAp4nSDdvG"
	rlusdCurrency = "524C555344000000000000000000000000000000"
	rippleEpoch   = 946684800
)

type fields = map[string]any

type xrplRPC struct {
	url    string
	client *http.Client
}

func defaultTestnetRPC() xrplRPC {
	return xrplRPC{url: testnetRPC, client: &http.Client{
		Timeout:       4 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}
}

func (r xrplRPC) call(ctx context.Context, method string, params fields, dest any) error {
	payload, err := json.Marshal(fields{"method": method, "params": []fields{params}})
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, r.url, bytes.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := r.client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("XRPL %s returned HTTP %d", method, res.StatusCode)
	}
	var envelope struct{ Result json.RawMessage }
	if err := json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&envelope); err != nil {
		return err
	}
	if err := json.Unmarshal(envelope.Result, dest); err != nil {
		return fmt.Errorf("decode XRPL %s: %w", method, err)
	}
	return nil
}

type ledger struct {
	Error     string
	Validated bool
	Index     uint32 `json:"ledger_index"`
	Close     struct {
		Time uint32 `json:"close_time"`
	} `json:"ledger"`
}

func (r xrplRPC) validatedLedger(ctx context.Context) (ledger, error) {
	var result ledger
	err := r.call(ctx, "ledger", fields{"ledger_index": "validated"}, &result)
	if err == nil && (!result.Validated || result.Index == 0 || result.Close.Time == 0 || result.Error != "") {
		err = fmt.Errorf("XRPL did not return a validated ledger: %s", result.Error)
	}
	return result, err
}

func hexUpper(data []byte) string { return strings.ToUpper(hex.EncodeToString(data)) }

func escrowCondition(preimage []byte) string {
	digest := sha256.Sum256(preimage)
	return "A0258020" + hexUpper(digest[:]) + "810120"
}

type accountData struct {
	Sequence   uint32
	Flags      uint32
	OwnerCount uint32
	Balance    string
}

func (r xrplRPC) accountInfo(ctx context.Context, address string, index uint32) (accountData, error) {
	var result struct {
		Error     string
		Validated bool
		Index     uint32      `json:"ledger_index"`
		Data      accountData `json:"account_data"`
	}
	if err := r.call(ctx, "account_info", fields{"account": address, "ledger_index": index}, &result); err != nil {
		return accountData{}, err
	}
	if !result.Validated || result.Index != index || result.Error != "" || result.Data.Sequence == 0 {
		return accountData{}, fmt.Errorf("XRPL account %s unavailable at validated ledger %d: %s", address, index, result.Error)
	}
	return result.Data, nil
}

const claimFeeMultiplier = 35
const maxFeeDrops = 100_000

func (r xrplRPC) openFee(ctx context.Context) (uint64, error) {
	var fee struct {
		Drops struct {
			Open string `json:"open_ledger_fee"`
		}
	}
	if err := r.call(ctx, "fee", fields{}, &fee); err != nil {
		return 0, err
	}
	drops, err := strconv.ParseUint(fee.Drops.Open, 10, 32)
	if err != nil || drops == 0 {
		return 0, fmt.Errorf("invalid XRPL open-ledger fee")
	}
	return drops, nil
}

func (r xrplRPC) sign(ctx context.Context, signer *wallet.Wallet, tx fields, l ledger, op Operation, ref EscrowRef) (attempt, error) {
	address := string(signer.GetAddress())
	account, err := r.accountInfo(ctx, address, l.Index)
	if err != nil {
		return attempt{}, err
	}
	drops, err := r.openFee(ctx)
	if err != nil {
		return attempt{}, err
	}
	if op == Claim {
		drops *= claimFeeMultiplier
	} // Reference fee plus PREIMAGE-SHA-256 fulfillment surcharge.
	if drops > maxFeeDrops {
		return attempt{}, fmt.Errorf("XRPL fee exceeds 100000 drops")
	}
	last := l.Index + 20
	tx["Account"], tx["Sequence"], tx["Fee"], tx["LastLedgerSequence"] = address, account.Sequence, strconv.FormatUint(drops, 10), last
	blob, _, err := signer.Sign(tx)
	if err != nil {
		return attempt{}, err
	}
	encoded, err := hex.DecodeString(blob)
	if err != nil {
		return attempt{}, err
	}
	digest := sha512.Sum512(append([]byte{0x54, 0x58, 0x4e, 0x00}, encoded...))
	if op == Create {
		ref = EscrowRef{Owner: address, Sequence: account.Sequence}
	}
	return attempt{Result: Result{Escrow: ref, TxHash: hexUpper(digest[:32]), Status: Pending}, Blob: blob, Signer: address, FirstLedger: l.Index + 1, LastLedger: last}, nil
}

// Reconciliation distinguishes provisional responses from validated metadata and
// requires complete ledger history before concluding an expired hash was absent.
func (r xrplRPC) reconcile(ctx context.Context, a attempt, resubmit bool) (Result, error) {
	var tx struct {
		Error       string
		SearchedAll bool `json:"searched_all"`
		Validated   bool
		Meta        struct {
			Code string `json:"TransactionResult"`
		}
	}
	p := fields{"transaction": a.Result.TxHash, "min_ledger": a.FirstLedger, "max_ledger": a.LastLedger}
	if err := r.call(ctx, "tx", p, &tx); err != nil {
		return a.Result, err
	}
	result := a.Result
	switch {
	case tx.Validated && tx.Error == "" && tx.Meta.Code != "":
		if tx.Meta.Code == "tesSUCCESS" {
			result.Status = Succeeded
		} else {
			result.Status, result.FailureReason = Failed, tx.Meta.Code
		}
	case tx.Error == "txnNotFound":
		current, err := r.validatedLedger(ctx)
		if err != nil {
			return result, err
		}
		if current.Index >= a.LastLedger {
			if !tx.SearchedAll {
				return result, fmt.Errorf("incomplete validated history for %s", result.TxHash)
			}
			result.Status, result.FailureReason = Failed, "last_ledger_sequence_expired"
		} else if resubmit {
			return result, r.submit(ctx, a.Blob)
		}
	case tx.Error != "":
		return result, fmt.Errorf("XRPL tx lookup: %s", tx.Error)
	}
	return result, nil
}

func (r xrplRPC) submit(ctx context.Context, blob string) error {
	var response struct {
		Error        string
		EngineResult string `json:"engine_result"`
	}
	if err := r.call(ctx, "submit", fields{"tx_blob": blob}, &response); err != nil {
		return err
	}
	if response.Error != "" || response.EngineResult == "" {
		return fmt.Errorf("XRPL submit: %s", response.Error)
	}
	// Engine results from submit are provisional; only tx metadata finalizes.
	return nil
}

func ledgerDeadline(deadline time.Time) int64 {
	seconds := deadline.Unix() - rippleEpoch
	if deadline.Nanosecond() != 0 {
		seconds++
	}
	return seconds
}
