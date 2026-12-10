package api

import (
	"net/http"

	"github.com/kasa-kasa-kasa/ft_xrpl2026/backend/internal/settlement"
	"github.com/labstack/echo/v4"
)

type transaction struct {
	GrantID        string               `json:"grant_id"`
	Operation      settlement.Operation `json:"operation"`
	Status         settlement.Status    `json:"status"`
	TxHash         string               `json:"tx_hash"`
	EscrowOwner    string               `json:"escrow_owner"`
	EscrowSequence uint32               `json:"escrow_sequence"`
}

func canViewDonation(owner string, fund donation) bool {
	return fund.DonorID == owner || (fund.DonorID == poolID && owner == municipalityID)
}

func (api *API) donationTransactions(c echo.Context) error {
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
	items := make([]transaction, 0)
	for _, a := range api.data.Allocations {
		if a.DonationID != fund.ID {
			continue
		}
		for _, op := range []settlement.Operation{settlement.Create, settlement.Claim, settlement.Refund} {
			if result, ok := a.Results[op]; ok {
				items = append(items, transaction{
					GrantID: a.ID, Operation: op, Status: result.Status, TxHash: result.TxHash,
					EscrowOwner: result.Escrow.Owner, EscrowSequence: result.Escrow.Sequence,
				})
			}
		}
	}
	return c.JSON(http.StatusOK, map[string]any{"items": items})
}
