package api

import (
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/kasa-kasa-kasa/ft_xrpl2026/backend/internal/grants"
	"github.com/kasa-kasa-kasa/ft_xrpl2026/backend/internal/residents"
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

type resident = residents.Profile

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
	Region     string
	Terms      settlement.Grant
	Results    operationStatuses
}

type API struct {
	mu               sync.Mutex
	workerMu         sync.Mutex
	now              func() time.Time
	service          settlement.Service
	demo             *settlement.Mock
	path             string
	data             snapshot
	residents        map[string]resident
	sources          map[string]donor
	floodGrantAmount string
}

func (api *API) newAllocation(residentID, fundingWallet string, grant Grant) *allocation {
	grant.ID = grants.NewID()
	grant.Status = creating
	return &allocation{
		Grant: grant, ResidentID: residentID, Results: make(operationStatuses),
		Terms: settlement.Grant{
			ID: grant.ID, FundingWallet: fundingWallet, RecipientWallet: api.residents[residentID].Wallet,
			AmountRLUSD: grant.Amount, ClaimDeadline: grant.ClaimDeadline,
		},
	}
}

func (api *API) Register(e *echo.Echo) {
	api.registerRoutes(e.Group(""))
	api.registerRoutes(e.Group("/api"))
}

func (api *API) registerRoutes(e *echo.Group) {
	e.GET("/me/grants", api.listGrants)
	e.POST("/accept", api.accept)
	e.POST("/demo/flood/replay", api.replayFlood)
	e.GET("/disasters", api.listDisasters)
	e.GET("/disasters/:disaster_id/projects", api.listProjects)
	e.POST("/projects", api.createProject)
	e.POST("/donations", api.createDonation)
	e.GET("/projects/:project_id/donations", api.listProjectDonations)
	e.GET("/donations/:donation_id", api.getDonation)
	e.GET("/donations/:donation_id/dashboard", api.donationDashboard)
	e.GET("/donations/:donation_id/transactions", api.donationTransactions)
	e.GET("/donors/me/summary", api.donorSummary)
}

func (api *API) residentID(c echo.Context) (string, error) {
	auth := c.Request().Header.Get("Authorization")
	if id, ok := strings.CutPrefix(auth, "Bearer demo-"); ok {
		if _, exists := api.residents[id]; exists {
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
			if api.ineligibleEmergencyGrant(a) && a.Status != received && a.Status != processing {
				continue
			}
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
		if api.ineligibleEmergencyGrant(a) {
			return echo.NewHTTPError(http.StatusConflict, "grant does not meet the emergency eligibility policy")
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
