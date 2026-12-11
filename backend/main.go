package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/kasa-kasa-kasa/ft_xrpl2026/backend/internal/api"
	"github.com/kasa-kasa-kasa/ft_xrpl2026/backend/internal/residents"
	"github.com/kasa-kasa-kasa/ft_xrpl2026/backend/internal/settlement"
	"github.com/labstack/echo/v4"
)

func main() {
	e := echo.New()
	endpoint := os.Getenv("XRPL_SETTLEMENT_URL")
	mode := os.Getenv("XRPL_SETTLEMENT_MODE")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	profiles, err := residents.LoadFromEnvironment(ctx)
	cancel()
	if err != nil {
		e.Logger.Fatal(err)
	}
	backend, err := openAPI(mode, endpoint, profiles)
	if err != nil {
		e.Logger.Fatal(err)
	}
	if amount := os.Getenv("XRPL_FLOOD_GRANT_AMOUNT"); amount != "" {
		if err := backend.SetFloodGrantAmount(amount); err != nil {
			e.Logger.Fatal(err)
		}
	}

	e.GET("/", func(c echo.Context) error {
		return c.String(http.StatusOK, "Hello, Echo!")
	})
	backend.Register(e)
	if directory := os.Getenv("XRPL_FLOOD_ORACLE_DIR"); directory != "" {
		go backend.WatchFloods(context.Background(), directory, func(err error) {
			e.Logger.Errorf("flood oracle: %v", err)
		})
	}

	go func() {
		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()
		for range ticker.C {
			err := backend.Reconcile(context.Background())
			if err != nil {
				e.Logger.Error(err)
			}
		}
	}()
	address := ":8080"
	if mode == "testnet" || endpoint != "" {
		address = "127.0.0.1:8080"
	}
	e.Logger.Fatal(e.Start(address))
}

func openAPI(mode, endpoint string, profiles map[string]residents.Profile) (*api.API, error) {
	path := os.Getenv("XRPL_API_STATE")
	walletConfig := os.Getenv("XRPL_WALLET_CONFIG")
	switch mode {
	case "", "testnet":
	default:
		return nil, fmt.Errorf("unknown XRPL_SETTLEMENT_MODE %q", mode)
	}
	if mode == "testnet" {
		if endpoint != "" {
			return nil, fmt.Errorf("unset XRPL_SETTLEMENT_URL for in-process Testnet settlement")
		}
		if path == "" || walletConfig == "" {
			return nil, fmt.Errorf("Testnet mode requires XRPL_API_STATE and XRPL_WALLET_CONFIG")
		}
		var seeds []string
		if err := json.Unmarshal([]byte(os.Getenv("XRPL_SETTLEMENT_SEEDS")), &seeds); err != nil {
			return nil, fmt.Errorf("XRPL_SETTLEMENT_SEEDS must be a JSON array of Testnet funding seeds")
		}
		journal := os.Getenv("XRPL_SETTLEMENT_STATE")
		if journal == "" {
			journal = "demo-data/escrow.json"
		}
		statePath, err := filepath.Abs(path)
		if err != nil {
			return nil, err
		}
		journalPath, err := filepath.Abs(journal)
		if err != nil {
			return nil, err
		}
		if strings.EqualFold(statePath, journalPath) {
			return nil, fmt.Errorf("XRPL_API_STATE and XRPL_SETTLEMENT_STATE must use different files")
		}
		service, err := settlement.NewAdapter(journal, seeds)
		if err != nil {
			return nil, err
		}
		return api.NewConnected(time.Now, service, path, walletConfig, profiles)
	}
	if endpoint != "" {
		service, err := settlement.NewHTTPClient(endpoint, os.Getenv("XRPL_SETTLEMENT_TOKEN"))
		if err != nil {
			return nil, err
		}
		return api.NewConnected(time.Now, service, path, walletConfig, profiles)
	}
	if path == "" {
		path = "demo-data/state.json"
	}
	return api.NewDemo(time.Now, path, profiles)
}
