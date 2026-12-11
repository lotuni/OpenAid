package api

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	addresscodec "github.com/Peersyst/xrpl-go/address-codec"
	"github.com/kasa-kasa-kasa/ft_xrpl2026/backend/internal/residents"
	"github.com/kasa-kasa-kasa/ft_xrpl2026/backend/internal/settlement"
	"github.com/kasa-kasa-kasa/ft_xrpl2026/backend/internal/statefile"
)

type DonorWallet struct {
	Wallet string `json:"wallet"`
	Budget string `json:"budget"`
}

type WalletConfig struct {
	Donors    map[string]DonorWallet `json:"donors"`
	Residents map[string]string      `json:"residents"`
}

// SetFloodGrantAmount configures the per-resident amount for new emergency grants.
func (api *API) SetFloodGrantAmount(amount string) error {
	value, ok := cents(amount)
	if !ok {
		return fmt.Errorf("invalid emergency grant amount %q", amount)
	}
	api.mu.Lock()
	defer api.mu.Unlock()
	api.floodGrantAmount = decimal(value)
	return nil
}

func LoadWalletConfig(path string) (WalletConfig, error) {
	config := WalletConfig{Donors: make(map[string]DonorWallet), Residents: make(map[string]string)}
	if path == "" {
		return config, fmt.Errorf("XRPL_WALLET_CONFIG is required")
	}
	content, err := os.ReadFile(path)
	if err != nil {
		return config, err
	}
	var entries WalletConfig
	if err := json.Unmarshal(content, &entries); err != nil {
		return config, err
	}
	for _, id := range []string{municipalityID, npoID, poolID} {
		account := entries.Donors[id]
		_, valid := cents(account.Budget)
		if !valid || !addresscodec.IsValidClassicAddress(account.Wallet) {
			return config, fmt.Errorf("invalid Testnet wallet or budget for %s", id)
		}
		config.Donors[id] = account
	}
	for _, id := range []string{"resident-a", "resident-b"} {
		if entries.Residents[id] == "" {
			return config, fmt.Errorf("missing Testnet recipient wallet for %s", id)
		}
	}
	for id, wallet := range entries.Residents {
		if !addresscodec.IsValidClassicAddress(wallet) {
			return config, fmt.Errorf("invalid Testnet recipient wallet for %s", id)
		}
		config.Residents[id] = wallet
	}
	return config, nil
}

// NewConnected configures the demo with external settlement and Testnet wallets.
func NewConnected(now func() time.Time, service settlement.Service, path, configPath string, profiles map[string]residents.Profile) (*API, error) {
	if path == "" {
		return nil, fmt.Errorf("connected mode requires XRPL_API_STATE and XRPL_WALLET_CONFIG")
	}
	config, err := LoadWalletConfig(configPath)
	if err != nil {
		return nil, err
	}
	api, err := newAPI(now, service, path, profiles)
	if err != nil {
		return nil, err
	}
	for id, source := range api.sources {
		terms := config.Donors[id]
		capacity, _ := cents(terms.Budget)
		source.Wallet = terms.Wallet
		source.BudgetCents = capacity
		api.sources[id] = source
	}
	for id, person := range api.residents {
		if wallet := config.Residents[id]; wallet != "" {
			person.Wallet = wallet
		}
		if !addresscodec.IsValidClassicAddress(person.Wallet) {
			return nil, fmt.Errorf("invalid Testnet recipient wallet for %s", id)
		}
		api.residents[id] = person
	}
	if err := api.configureMode("testnet"); err != nil {
		return nil, err
	}
	return api, nil
}

func (api *API) configureMode(mode string) error {
	if api.data.Mode == mode && api.data.Version == statusOnlySnapshot {
		return nil
	}
	if api.data.Version > statusOnlySnapshot {
		return fmt.Errorf("unsupported grant state version %d", api.data.Version)
	}
	if api.data.Mode != mode && (api.data.Mode != "" || (mode != "mock" && len(api.data.Allocations) != 0)) {
		return fmt.Errorf("state path belongs to another settlement mode")
	}
	api.data.Mode = mode
	api.data.Version = statusOnlySnapshot
	return statefile.Save(api.path, &api.data)
}
