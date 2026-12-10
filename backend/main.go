package main

import (
	"context"
	"net/http"
	"os"
	"time"

	"github.com/kasa-kasa-kasa/ft_xrpl2026/backend/internal/api"
	"github.com/labstack/echo/v4"
)

func main() {
	e := echo.New()
	path := os.Getenv("XRPL_API_STATE")
	if path == "" {
		path = "demo-data/state.json"
	}
	demo, err := api.NewDemo(time.Now, path)
	if err != nil {
		e.Logger.Fatal(err)
	}

	e.GET("/", func(c echo.Context) error {
		return c.String(http.StatusOK, "Hello, Echo!")
	})
	demo.Register(e)

	go func() {
		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()
		for range ticker.C {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			err := demo.Reconcile(ctx)
			cancel()
			if err != nil {
				e.Logger.Error(err)
			}
		}
	}()
	e.Logger.Fatal(e.Start(":8080"))
}
