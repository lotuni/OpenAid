package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/Peersyst/xrpl-go/pkg/crypto"
	"github.com/Peersyst/xrpl-go/xrpl/wallet"
	"github.com/kasa-kasa-kasa/ft_xrpl2026/backend/internal/residents"
)

func TestOpenInProcessTestnet(t *testing.T) {
	signer, err := wallet.New(crypto.ED25519())
	if err != nil {
		t.Fatal(err)
	}
	address := string(signer.GetAddress())
	donor := fmt.Sprintf(`{"wallet":%q,"budget":"100.00"}`, address)
	config := fmt.Sprintf(`{"donors":{"municipality":%s,"npo":%s,"municipal-pool":%s},"residents":{"resident-a":%q,"resident-b":%q,"resident-kawagoe-350947":%q}}`,
		donor, donor, donor, address, address, address)
	dir := t.TempDir()
	configPath := filepath.Join(dir, "wallets.json")
	if err := os.WriteFile(configPath, []byte(config), 0600); err != nil {
		t.Fatal(err)
	}
	state := filepath.Join(dir, "api.json")
	t.Setenv("XRPL_API_STATE", state)
	t.Setenv("XRPL_WALLET_CONFIG", configPath)
	t.Setenv("XRPL_SETTLEMENT_SEEDS", fmt.Sprintf("[%q]", signer.Seed))
	profiles := map[string]residents.Profile{
		"resident-a":              {ID: "resident-a", Wallet: "demo-resident-a"},
		"resident-b":              {ID: "resident-b", Wallet: "demo-resident-b"},
		"resident-kawagoe-350947": {ID: "resident-kawagoe-350947", Wallet: "demo-resident-kawagoe-350947"},
	}
	t.Setenv("XRPL_SETTLEMENT_STATE", state)
	if _, err := openAPI("testnet", "", profiles); err == nil {
		t.Fatal("Testnet started with a shared API and settlement snapshot")
	}
	t.Setenv("XRPL_SETTLEMENT_STATE", filepath.Join(dir, "escrow.json"))
	for range 2 {
		if _, err := openAPI("testnet", "", profiles); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := openAPI("", "", profiles); err == nil {
		t.Fatal("mock mode opened the Testnet API snapshot")
	}
}
