package api

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"time"

	"github.com/kasa-kasa-kasa/ft_xrpl2026/backend/internal/settlement"
	"github.com/kasa-kasa-kasa/ft_xrpl2026/backend/internal/statefile"
)

var walletPattern = regexp.MustCompile(`^r[1-9A-HJ-NP-Za-km-z]{24,34}$`)

// NewConnected configures the demo with external settlement and Testnet wallets.
func NewConnected(now func() time.Time, service settlement.Service, path, configPath string) (*API, error) {
	if path == "" || configPath == "" {
		return nil, fmt.Errorf("connected mode requires XRPL_API_STATE and XRPL_WALLET_CONFIG")
	}
	content, err := os.ReadFile(configPath)
	if err != nil {
		return nil, err
	}
	var config struct {
		Donors map[string]struct {
			Wallet string `json:"wallet"`
			Budget string `json:"budget"`
		} `json:"donors"`
		Residents map[string]string `json:"residents"`
	}
	if err := json.Unmarshal(content, &config); err != nil {
		return nil, err
	}
	api, err := newAPI(now, service, path)
	if err != nil {
		return nil, err
	}
	for id, source := range api.sources {
		terms := config.Donors[id]
		capacity, valid := cents(terms.Budget)
		if !valid || !walletPattern.MatchString(terms.Wallet) {
			return nil, fmt.Errorf("invalid Testnet wallet or budget for %s", id)
		}
		source.Wallet = terms.Wallet
		source.BudgetCents = capacity
		api.sources[id] = source
	}
	for id, person := range api.residents {
		wallet := config.Residents[id]
		if !walletPattern.MatchString(wallet) {
			return nil, fmt.Errorf("invalid Testnet recipient wallet for %s", id)
		}
		person.Wallet = wallet
		api.residents[id] = person
	}
	if err := api.configureMode("testnet"); err != nil {
		return nil, err
	}
	return api, nil
}

func (api *API) configureMode(mode string) error {
	if api.data.Mode != mode && (api.data.Mode != "" || (mode != "mock" && len(api.data.Allocations) != 0)) {
		return fmt.Errorf("state path belongs to another settlement mode")
	}
	const statusOnlyVersion = 1
	if api.data.Version > statusOnlyVersion {
		return fmt.Errorf("unsupported state version %d", api.data.Version)
	}
	if api.data.Mode == mode && api.data.Version == statusOnlyVersion {
		return nil
	}
	// Rewrite legacy snapshots on startup, including when no grant needs reconciliation.
	api.data.Mode = mode
	api.data.Version = statusOnlyVersion
	return statefile.Save(api.path, &api.data)
}
