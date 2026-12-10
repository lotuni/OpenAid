package api

import (
	"cmp"
	"net/http"
	"slices"

	"github.com/kasa-kasa-kasa/ft_xrpl2026/backend/internal/settlement"
	"github.com/labstack/echo/v4"
)

func usesBudget(a *allocation) bool {
	return !(a.Status == failed && a.Results[settlement.Create].Status != settlement.Succeeded) &&
		a.Results[settlement.Refund].Status != settlement.Succeeded
}

func (api *API) availableBudget(owner string) int64 {
	available := api.sources[owner].BudgetCents
	for _, a := range api.data.Allocations {
		if api.data.Donations[a.DonationID].DonorID == owner && usesBudget(a) {
			amount, _ := cents(a.Amount)
			available -= amount
		}
	}
	return max(0, available)
}

type regionalTotals struct {
	Region         string `json:"region"`
	ReceivedCount  int    `json:"received_count"`
	ReceivedAmount string `json:"received_amount"`
	RefundedCount  int    `json:"refunded_count"`
	RefundedAmount string `json:"refunded_amount"`
	receivedCents  int64
	refundedCents  int64
}

type fundingSummary struct {
	DonorID         string           `json:"donor_id"`
	AvailableBudget string           `json:"available_budget"`
	Regions         []regionalTotals `json:"regions"`
}

func (api *API) donorSummary(c echo.Context) error {
	owner := staffID(c)
	if owner == "" {
		return echo.NewHTTPError(http.StatusUnauthorized, "donor authentication required")
	}
	owners := []string{owner}
	if owner == municipalityID {
		owners = append(owners, poolID)
	}

	api.mu.Lock()
	defer api.mu.Unlock()
	items := make([]fundingSummary, 0, len(owners))
	for _, donorID := range owners {
		items = append(items, fundingSummary{
			DonorID: donorID, AvailableBudget: decimal(api.availableBudget(donorID)),
			Regions: api.regionalTotals(donorID),
		})
	}
	return c.JSON(http.StatusOK, map[string]any{"items": items})
}

func (api *API) regionalTotals(owner string) []regionalTotals {
	totals := map[string]regionalTotals{}
	for _, a := range api.data.Allocations {
		if api.data.Donations[a.DonationID].DonorID != owner {
			continue
		}
		region := a.Region
		if region == "" {
			// Allocations persisted before region tracking use the project's first disaster.
			p := api.data.Projects[a.ProjectID]
			if len(p.DisasterIDs) > 0 {
				region = api.data.Disasters[p.DisasterIDs[0]].Region
			}
		}
		total := totals[region]
		total.Region = region
		amount, _ := cents(a.Amount)
		if a.Results[settlement.Claim].Status == settlement.Succeeded {
			total.ReceivedCount++
			total.receivedCents += amount
		}
		if a.Results[settlement.Refund].Status == settlement.Succeeded {
			total.RefundedCount++
			total.refundedCents += amount
		}
		total.ReceivedAmount = decimal(total.receivedCents)
		total.RefundedAmount = decimal(total.refundedCents)
		totals[region] = total
	}
	items := make([]regionalTotals, 0, len(totals))
	for _, total := range totals {
		items = append(items, total)
	}
	slices.SortFunc(items, func(a, b regionalTotals) int { return cmp.Compare(a.Region, b.Region) })
	return items
}
