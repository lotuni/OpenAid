package api

import (
	"net/http"
	"time"

	"github.com/kasa-kasa-kasa/ft_xrpl2026/backend/internal/settlement"
	"github.com/labstack/echo/v4"
)

const (
	refundPending = "refund_pending"
	refunded      = "refunded"
)

type grantTotal struct {
	Count  int    `json:"count"`
	Amount string `json:"amount"`
	cents  int64
}

type donationDashboard struct {
	DonationID string                `json:"donation_id"`
	ProjectID  string                `json:"project_id"`
	DonorID    string                `json:"donor_id"`
	AsOf       time.Time             `json:"as_of"`
	Budget     string                `json:"budget"`
	UsedBudget string                `json:"used_budget"`
	Totals     map[string]grantTotal `json:"totals"`
}

func (api *API) getDonationDashboard(c echo.Context) error {
	api.mu.Lock()
	fund, ok := api.data.Donations[c.Param("donation_id")]
	if !ok {
		api.mu.Unlock()
		return echo.NewHTTPError(http.StatusNotFound, "donation not found")
	}

	at := api.now()
	budget, _ := cents(fund.Budget)
	result := donationDashboard{
		DonationID: fund.ID, ProjectID: fund.ProjectID, DonorID: fund.DonorID,
		AsOf: at, Budget: decimal(budget),
		Totals: map[string]grantTotal{
			claimable: {}, processing: {}, received: {}, refundPending: {}, refunded: {},
		},
	}
	var used int64
	for _, a := range api.data.Allocations {
		if a.DonationID != fund.ID {
			continue
		}
		amount, _ := cents(a.Amount)
		if usesBudget(a) {
			used += amount
		}
		status := dashboardStatus(a, fund.OpensAt, at)
		if status != "" {
			total := result.Totals[status]
			total.Count++
			total.cents += amount
			result.Totals[status] = total
		}
	}
	api.mu.Unlock()

	result.UsedBudget = decimal(used)
	for status, total := range result.Totals {
		total.Amount = decimal(total.cents)
		result.Totals[status] = total
	}
	return c.JSON(http.StatusOK, result)
}

func dashboardStatus(a *allocation, opensAt, at time.Time) string {
	switch {
	case a.Results[settlement.Refund].Status == settlement.Succeeded:
		return refunded
	case a.Status == received:
		return received
	case a.Status == processing:
		return processing
	case a.Results[settlement.Create].Status != settlement.Succeeded:
		return ""
	case !at.Before(a.ClaimDeadline):
		return refundPending
	case a.Status == claimable && !at.Before(opensAt):
		return claimable
	default:
		return ""
	}
}
