package api

import (
	"net/http"
	"time"

	"github.com/kasa-kasa-kasa/ft_xrpl2026/backend/internal/settlement"
	"github.com/labstack/echo/v4"
)

type dashboardTotal struct {
	Count  int    `json:"count"`
	Amount string `json:"amount"`
}

type donationDashboard struct {
	DonationID string                    `json:"donation_id"`
	ProjectID  string                    `json:"project_id"`
	DonorID    string                    `json:"donor_id"`
	AsOf       time.Time                 `json:"as_of"`
	Budget     string                    `json:"budget"`
	UsedBudget string                    `json:"used_budget"`
	Totals     map[string]dashboardTotal `json:"totals"`
}

func (api *API) donationDashboard(c echo.Context) error {
	owner := staffID(c)
	if owner == "" {
		return echo.NewHTTPError(http.StatusUnauthorized, "donor authentication required")
	}
	api.mu.Lock()
	defer api.mu.Unlock()
	fund, ok := api.data.Donations[c.Param("donation_id")]
	if !ok || !canViewDonation(owner, fund) {
		return echo.NewHTTPError(http.StatusNotFound, "donation not found")
	}
	at := api.now()
	counts := make(map[string]int)
	amounts := make(map[string]int64)
	var used int64
	for _, a := range api.data.Allocations {
		if a.DonationID != fund.ID {
			continue
		}
		amount, _ := cents(a.Amount)
		if usesBudget(a) {
			used += amount
		}
		if status := dashboardStatus(a, fund, at, api.ineligibleEmergencyGrant(a)); status != "" {
			counts[status]++
			amounts[status] += amount
		}
	}
	totals := make(map[string]dashboardTotal, 5)
	for _, status := range []string{claimable, processing, received, "refund_pending", "refunded"} {
		totals[status] = dashboardTotal{Count: counts[status], Amount: decimal(amounts[status])}
	}
	budget, _ := cents(fund.Budget)
	return c.JSON(http.StatusOK, donationDashboard{
		DonationID: fund.ID, ProjectID: fund.ProjectID, DonorID: fund.DonorID, AsOf: at,
		Budget: decimal(budget), UsedBudget: decimal(used), Totals: totals,
	})
}

func dashboardStatus(a *allocation, fund donation, at time.Time, blocked bool) string {
	switch {
	case a.Results[settlement.Refund] == settlement.Succeeded:
		return "refunded"
	case a.Results[settlement.Claim] == settlement.Succeeded:
		return received
	case a.Status == processing:
		return processing
	case a.Results[settlement.Create] != settlement.Succeeded:
		return ""
	case !at.Before(a.ClaimDeadline):
		return "refund_pending"
	case a.Status == claimable && !blocked && !at.Before(fund.OpensAt):
		return claimable
	default:
		return ""
	}
}
