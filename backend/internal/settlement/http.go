package settlement

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// HTTPClient forwards the Go settlement contract to a separately deployed adapter.
type HTTPClient struct {
	base   *url.URL
	token  string
	client *http.Client
}

var _ Service = (*HTTPClient)(nil)
var _ Inspector = (*HTTPClient)(nil)

const inspectionHeader = "X-Settlement-Inspection"

func NewHTTPClient(endpoint, token string) (*HTTPClient, error) {
	base, err := url.Parse(endpoint)
	if err != nil || base.Hostname() == "" || base.User != nil || base.RawQuery != "" || base.Fragment != "" {
		return nil, fmt.Errorf("invalid settlement endpoint")
	}
	host := base.Hostname()
	ip := net.ParseIP(host)
	loopback := strings.EqualFold(host, "localhost") || (ip != nil && ip.IsLoopback())
	if base.Scheme != "https" && (base.Scheme != "http" || !loopback) {
		return nil, fmt.Errorf("settlement endpoint requires HTTPS or loopback HTTP")
	}
	return &HTTPClient{
		base: base, token: token,
		client: &http.Client{
			Timeout: 5 * time.Second,
			CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}, nil
}

func (c *HTTPClient) CreateEscrow(ctx context.Context, grant Grant) (Result, error) {
	input := struct {
		GrantID         string    `json:"grant_id"`
		FundingWallet   string    `json:"funding_wallet"`
		RecipientWallet string    `json:"recipient_wallet"`
		Amount          string    `json:"amount_rlusd"`
		Deadline        time.Time `json:"claim_deadline_at"`
	}{grant.ID, grant.FundingWallet, grant.RecipientWallet, grant.AmountRLUSD, grant.ClaimDeadline}
	payload, err := json.Marshal(input)
	if err != nil {
		return Result{}, err
	}
	return c.operation(ctx, http.MethodPut, grant.ID, Create, payload)
}

func (c *HTTPClient) ClaimEscrow(ctx context.Context, id string) (Result, error) {
	return c.operation(ctx, http.MethodPut, id, Claim, nil)
}

func (c *HTTPClient) RefundEscrow(ctx context.Context, id string) (Result, error) {
	return c.operation(ctx, http.MethodPut, id, Refund, nil)
}

func (c *HTTPClient) Lookup(ctx context.Context, id string, op Operation) (Result, error) {
	return c.operation(ctx, http.MethodGet, id, op, nil)
}

func (c *HTTPClient) operation(ctx context.Context, method, id string, op Operation, payload []byte) (Result, error) {
	endpoint := c.base.JoinPath("v1", "grants", url.PathEscape(id), string(op))
	return c.request(ctx, method, endpoint, payload, false)
}

func (c *HTTPClient) Inspect(ctx context.Context, id string, op Operation) (Result, error) {
	endpoint := c.base.JoinPath("v1", "grants", url.PathEscape(id), string(op), "inspect")
	return c.request(ctx, http.MethodGet, endpoint, nil, true)
}

func (c *HTTPClient) request(ctx context.Context, method string, endpoint *url.URL, payload []byte, inspect bool) (Result, error) {
	req, err := http.NewRequestWithContext(ctx, method, endpoint.String(), bytes.NewReader(payload))
	if err != nil {
		return Result{}, err
	}
	req.Header.Set("Accept", "application/json")
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	res, err := c.client.Do(req)
	if err != nil {
		return Result{}, err
	}
	defer res.Body.Close()
	if inspect && res.Header.Get(inspectionHeader) != "true" {
		return Result{}, fmt.Errorf("settlement adapter does not support inspection without resubmission (HTTP %d)", res.StatusCode)
	}
	if method == http.MethodGet && res.StatusCode == http.StatusNotFound {
		return Result{}, ErrNotFound
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return Result{}, fmt.Errorf("settlement adapter returned HTTP %d", res.StatusCode)
	}

	var body struct {
		Escrow struct {
			Owner    string `json:"owner"`
			Sequence uint32 `json:"sequence"`
		} `json:"escrow"`
		TxHash        string `json:"tx_hash"`
		Status        Status `json:"status"`
		FailureReason string `json:"failure_reason"`
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 64<<10)).Decode(&body); err != nil {
		return Result{}, fmt.Errorf("read settlement response: %w", err)
	}
	switch body.Status {
	case Pending, Failed:
	case Succeeded:
		if body.TxHash == "" || body.Escrow.Owner == "" || body.Escrow.Sequence == 0 {
			return Result{}, fmt.Errorf("confirmed settlement response is missing transaction or escrow identifiers")
		}
	default:
		return Result{}, fmt.Errorf("unknown settlement status %q", body.Status)
	}
	return Result{
		Escrow: EscrowRef{Owner: body.Escrow.Owner, Sequence: body.Escrow.Sequence},
		TxHash: body.TxHash, Status: body.Status, FailureReason: body.FailureReason,
	}, nil
}
