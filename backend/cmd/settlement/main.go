package main

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/kasa-kasa-kasa/ft_xrpl2026/backend/internal/api"
	"github.com/kasa-kasa-kasa/ft_xrpl2026/backend/internal/settlement"
)

func main() {
	check := len(os.Args) == 2 && os.Args[1] == "check"
	if len(os.Args) != 1 && !check {
		log.Fatal("usage: settlement [check]")
	}
	var seeds []string
	if err := json.Unmarshal([]byte(os.Getenv("XRPL_SETTLEMENT_SEEDS")), &seeds); err != nil {
		log.Fatal("XRPL_SETTLEMENT_SEEDS must be a JSON array of Testnet funding seeds")
	}
	if check {
		if err := checkWallets(seeds); err != nil {
			log.Fatal(err)
		}
		return
	}
	path := os.Getenv("XRPL_SETTLEMENT_STATE")
	if path == "" {
		path = "demo-data/escrow.json"
	}
	adapter, err := settlement.NewAdapter(path, seeds)
	if err != nil {
		log.Fatal(err)
	}

	token := os.Getenv("XRPL_SETTLEMENT_TOKEN")
	handler := settlement.Handler(adapter)
	server := &http.Server{
		Addr:              "127.0.0.1:8090",
		ReadHeaderTimeout: 3 * time.Second,
		ReadTimeout:       5 * time.Second,
		WriteTimeout:      8 * time.Second,
		IdleTimeout:       30 * time.Second,
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if token != "" && subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte("Bearer "+token)) != 1 {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}
			handler.ServeHTTP(w, r)
		}),
	}
	log.Printf("XRPL Testnet settlement listening on %s", server.Addr)
	log.Fatal(server.ListenAndServe())
}

func checkWallets(seeds []string) error {
	config, err := api.LoadWalletConfig(os.Getenv("XRPL_WALLET_CONFIG"))
	if err != nil {
		return err
	}
	funding := make([]settlement.FundingCheck, 0, len(config.Donors))
	for _, donor := range config.Donors {
		funding = append(funding, settlement.FundingCheck{Wallet: donor.Wallet, Budget: donor.Budget})
	}
	recipients := make([]string, 0, len(config.Residents))
	for _, address := range config.Residents {
		recipients = append(recipients, address)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	if err := settlement.CheckTestnet(ctx, os.Stdout, seeds, funding, recipients); err != nil {
		return err
	}
	log.Print("XRPL Testnet readiness check passed")
	return nil
}
