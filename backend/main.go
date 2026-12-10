package main

import (
	"context"
	"net/http"
	"time"

	"github.com/kasa-kasa-kasa/ft_xrpl2026/backend/internal/api"
	"github.com/labstack/echo/v4"
)

func main() {
	e := echo.New()
	demo, err := api.NewDemo(time.Now)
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
