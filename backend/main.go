package main

import (
	"context"
	"net/http"
	"os"
	"time"

	"github.com/kasa-kasa-kasa/ft_xrpl2026/backend/internal/api"
	"github.com/kasa-kasa-kasa/ft_xrpl2026/backend/internal/settlement"
	"github.com/labstack/echo/v4"
)

func main() {
	e := echo.New()
	endpoint := os.Getenv("XRPL_SETTLEMENT_URL")
	backend, err := openAPI(endpoint)
	if err != nil {
		e.Logger.Fatal(err)
	}

	e.GET("/", func(c echo.Context) error {
		return c.String(http.StatusOK, "Hello, Echo!")
	})
	backend.Register(e)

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
	if endpoint != "" {
		address = "127.0.0.1:8080"
	}
	e.Logger.Fatal(e.Start(address))
}

func openAPI(endpoint string) (*api.API, error) {
	path := os.Getenv("XRPL_API_STATE")
	if endpoint != "" {
		service, err := settlement.NewHTTPClient(endpoint, os.Getenv("XRPL_SETTLEMENT_TOKEN"))
		if err != nil {
			return nil, err
		}
		return api.NewConnected(time.Now, service, path, os.Getenv("XRPL_WALLET_CONFIG"))
	}
	if path == "" {
		path = "demo-data/state.json"
	}
	return api.NewDemo(time.Now, path)
}
