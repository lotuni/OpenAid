package api

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/kasa-kasa-kasa/ft_xrpl2026/backend/internal/grants"
	"github.com/kasa-kasa-kasa/ft_xrpl2026/backend/internal/settlement"
	"github.com/labstack/echo/v4"
)

const (
	creating   = "creating"
	claimable  = "claimable"
	processing = "processing"
	received   = "received"
	expired    = "expired"
	failed     = "failed"
)

type resident struct {
	ID        string
	Address   string
	Wallet    string
	Latitude  float64
	Longitude float64
	Age       int
	Sex       string
}

type Grant struct {
	ID            string    `json:"grant_id"`
	ProjectID     string    `json:"project_id"`
	ProjectName   string    `json:"project_name"`
	DonationID    string    `json:"donation_id"`
	DonorName     string    `json:"donor_name"`
	Amount        string    `json:"amount"`
	ClaimDeadline time.Time `json:"claim_deadline_at"`
	Status        string    `json:"status"`
}

type allocation struct {
	Grant
	ResidentID string
	Terms      settlement.Grant
	Results    map[settlement.Operation]settlement.Result
}

type API struct {
	mu        sync.Mutex
	now       func() time.Time
	service   settlement.Service
	demo      *settlement.Mock
	path      string
	data      snapshot
	residents map[string]resident
}

func (api *API) newAllocation(residentID, fundingWallet string, grant Grant) *allocation {
	grant.ID = grants.NewID()
	grant.Status = creating
	return &allocation{
		Grant: grant, ResidentID: residentID, Results: make(map[settlement.Operation]settlement.Result),
		Terms: settlement.Grant{
			ID: grant.ID, FundingWallet: fundingWallet, RecipientWallet: api.residents[residentID].Wallet,
			AmountRLUSD: grant.Amount, ClaimDeadline: grant.ClaimDeadline,
		},
	}
}

func (api *API) Register(e *echo.Echo) {
	e.GET("/me/grants", api.listGrants)
	e.POST("/accept", api.accept)
	e.POST("/demo/flood/replay", api.replayFlood)
	e.GET("/disasters", api.listDisasters)
	e.GET("/disasters/:disaster_id/projects", api.listProjects)
	e.POST("/projects", api.createProject)
	e.POST("/donations", api.createDonation)
	e.GET("/donations/:donation_id", api.getDonation)
}

func (api *API) residentID(c echo.Context) (string, error) {
	auth := c.Request().Header.Get("Authorization")
	for _, id := range []string{"resident-a", "resident-b"} {
		if auth == "Bearer demo-"+id {
			return id, nil
		}
	}
	return "", echo.NewHTTPError(http.StatusUnauthorized, "demo authentication required")
}

func (api *API) listGrants(c echo.Context) error {
	id, err := api.residentID(c)
	if err != nil {
		return err
	}

	api.mu.Lock()
	defer api.mu.Unlock()
	items := make([]Grant, 0)
	for _, a := range api.data.Allocations {
		if a.ResidentID == id && a.Status != creating && a.Status != failed &&
			!api.now().Before(api.data.Donations[a.DonationID].OpensAt) {
			grant := a.Grant
			if grant.Status == claimable && !api.now().Before(grant.ClaimDeadline) {
				grant.Status = expired
			}
			items = append(items, grant)
		}
	}
	return c.JSON(http.StatusOK, map[string]any{"items": items})
}

func (api *API) accept(c echo.Context) error {
	id, err := api.residentID(c)
	if err != nil {
		return err
	}
	var request struct {
		GrantID string `json:"grant_id"`
	}
	if err := c.Bind(&request); err != nil || request.GrantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "grant_id is required")
	}

	api.mu.Lock()
	defer api.mu.Unlock()
	for _, a := range api.data.Allocations {
		if a.ID != request.GrantID || a.ResidentID != id || a.Status == creating || a.Status == failed {
			continue
		}
		if !api.now().Before(a.ClaimDeadline) {
			return echo.NewHTTPError(http.StatusConflict, "grant has expired")
		}
		if a.Status != claimable || api.now().Before(api.data.Donations[a.DonationID].OpensAt) {
			return echo.NewHTTPError(http.StatusConflict, "grant is not claimable")
		}
		if err := api.change(func() { a.Status = processing }); err != nil {
			return err
		}
		return c.JSON(http.StatusAccepted, a.Grant)
	}
	return echo.NewHTTPError(http.StatusNotFound, "grant not found")
}

// Reconcile submits accepted claims and checks previously submitted operations.
func (api *API) Reconcile(ctx context.Context) error {
	api.mu.Lock()
	defer api.mu.Unlock()
	var reconcileErr error
	saveErr := api.change(func() {
		for _, a := range api.data.Allocations {
			var err error
			switch a.Status {
			case creating:
				err = api.reconcileCreate(ctx, a)
			case processing:
				err = api.reconcileClaim(ctx, a)
			}
			if err != nil {
				reconcileErr = errors.Join(reconcileErr, fmt.Errorf("grant %s: %w", a.ID, err))
			}
		}
	})
	return errors.Join(reconcileErr, saveErr)
}

func (api *API) reconcileCreate(ctx context.Context, a *allocation) error {
	result, err := api.service.Lookup(ctx, a.ID, settlement.Create)
	switch {
	case errors.Is(err, settlement.ErrNotFound):
		if !api.now().Before(a.ClaimDeadline) {
			a.Status = failed
			return nil
		}
		result, err = api.service.CreateEscrow(ctx, a.Terms)
	case err == nil && result.Status == settlement.Pending && api.demo != nil:
		result, err = api.demo.Resolve(a.ID, settlement.Create, "")
	}
	if err != nil {
		return err
	}
	a.Results[settlement.Create] = result
	switch result.Status {
	case settlement.Succeeded:
		a.Status = claimable
	case settlement.Failed:
		a.Status = failed
	}
	return nil
}

func (api *API) reconcileClaim(ctx context.Context, a *allocation) error {
	result, err := api.service.Lookup(ctx, a.ID, settlement.Claim)
	switch {
	case errors.Is(err, settlement.ErrNotFound):
		if !api.now().Before(a.ClaimDeadline) {
			a.Status = expired
			return nil
		}
		result, err = api.service.ClaimEscrow(ctx, a.ID)
	case err == nil && result.Status == settlement.Pending && api.demo != nil:
		result, err = api.demo.Resolve(a.ID, settlement.Claim, "")
	}
	if err != nil {
		return err
	}
	a.Results[settlement.Claim] = result
	switch result.Status {
	case settlement.Succeeded:
		a.Status = received
	case settlement.Failed:
		if api.now().Before(a.ClaimDeadline) {
			a.Status = failed
		} else {
			a.Status = expired
		}
	}
	return nil
}
