package api

import (
	"crypto/rand"
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/kasa-kasa-kasa/ft_xrpl2026/backend/internal/settlement"
	"github.com/labstack/echo/v4"
)

const (
	poolID         = "municipal-pool"
	municipalityID = "municipality"
	npoID          = "npo"
)

type donor struct {
	Name   string
	Wallet string
}

var demoDonors = map[string]donor{
	poolID:         {Name: "自治体緊急支援プール", Wallet: "demo-municipal-pool"},
	municipalityID: {Name: "自治体", Wallet: "demo-municipality"},
	npoID:          {Name: "NPO", Wallet: "demo-npo"},
}

func staffID(c echo.Context) string {
	switch c.Request().Header.Get("Authorization") {
	case "Bearer demo-municipality":
		return municipalityID
	case "Bearer demo-npo":
		return npoID
	default:
		return ""
	}
}

type policy struct {
	GrantAmount     string `json:"grant_amount"`
	DamageLevelFrom *int   `json:"damage_level_from,omitempty"`
	DamageLevelTo   *int   `json:"damage_level_to,omitempty"`
	AgeFrom         *int   `json:"age_from,omitempty"`
	AgeTo           *int   `json:"age_to,omitempty"`
	Sex             string `json:"sex,omitempty"`
}

type DonationRequest struct {
	ProjectID string    `json:"project_id"`
	DonorID   string    `json:"donor_id"`
	Budget    string    `json:"budget"`
	Policies  []policy  `json:"policies"`
	OpensAt   time.Time `json:"opens_at"`
	ClosesAt  time.Time `json:"closes_at"`
}

type donation struct {
	DonationRequest
	ID           string
	PlannedCount int
	PlannedCents int64
}

type donationDetail struct {
	DonationRequest
	ID             string `json:"id,omitempty"`
	DonatedNumber  int    `json:"donated_number"`
	UsedBudget     string `json:"used_budget"`
	EligibleNumber int    `json:"eligible_number"`
	PlannedBudget  string `json:"planned_budget"`
}

const maxCents = 10_000_000_000

var amountPattern = regexp.MustCompile(`^[0-9]+(\.[0-9]{1,2})?$`)

func cents(amount string) (int64, bool) {
	if !amountPattern.MatchString(amount) {
		return 0, false
	}
	whole, fraction, _ := strings.Cut(amount, ".")
	fraction = (fraction + "00")[:2]
	value, err := strconv.ParseInt(whole+fraction, 10, 64)
	return value, err == nil && value > 0 && value <= maxCents
}

func decimal(cents int64) string {
	return fmt.Sprintf("%d.%02d", cents/100, cents%100)
}

func opaqueID(prefix string) string {
	return prefix + "_" + rand.Text()
}

func validRange(from, to *int) bool {
	return (from == nil || *from >= 0) && (to == nil || *to >= 0) &&
		(from == nil || to == nil || *from <= *to)
}

func inRange(value int, from, to *int) bool {
	return (from == nil || value >= *from) && (to == nil || value <= *to)
}

type assignment struct {
	ResidentID string
	Cents      int64
}

func (api *API) plan(p project, policies []policy) []assignment {
	eligible := make([]assignment, 0)
	for id, person := range api.residents {
		var best int64
		for _, disasterID := range p.DisasterIDs {
			damage, assessed := api.data.Assessments[disasterID][id]
			if !assessed {
				continue
			}
			for _, rule := range policies {
				if inRange(damage.DamageLevel, rule.DamageLevelFrom, rule.DamageLevelTo) &&
					inRange(person.Age, rule.AgeFrom, rule.AgeTo) && (rule.Sex == "" || rule.Sex == person.Sex) {
					amount, _ := cents(rule.GrantAmount)
					best = max(best, amount)
				}
			}
		}
		if best > 0 {
			eligible = append(eligible, assignment{ResidentID: id, Cents: best})
		}
	}
	slices.SortFunc(eligible, func(a, b assignment) int { return strings.Compare(a.ResidentID, b.ResidentID) })
	return eligible
}

func sum(eligible []assignment) int64 {
	var total int64
	for _, item := range eligible {
		total += item.Cents
	}
	return total
}

func (api *API) reserve(p project, fund donation, eligible []assignment) {
	fund.PlannedCount = len(eligible)
	fund.PlannedCents = sum(eligible)
	api.data.Donations[fund.ID] = fund
	source := api.donors()[fund.DonorID]
	for _, item := range eligible {
		a := api.newAllocation(item.ResidentID, source.Wallet, Grant{
			ProjectID: p.ID, ProjectName: p.Name, DonationID: fund.ID, DonorName: source.Name,
			Amount: decimal(item.Cents), ClaimDeadline: fund.ClosesAt,
		})
		api.data.Allocations = append(api.data.Allocations, a)
	}
}

func (api *API) donors() map[string]donor {
	return demoDonors
}

func (api *API) createDonation(c echo.Context) error {
	owner := staffID(c)
	if owner == "" {
		return echo.NewHTTPError(http.StatusUnauthorized, "donor authentication required")
	}
	var terms DonationRequest
	if err := c.Bind(&terms); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid donation")
	}
	if terms.DonorID != owner {
		return echo.NewHTTPError(http.StatusForbidden, "donor_id does not match requester")
	}
	budget, validBudget := cents(terms.Budget)
	if !validBudget || len(terms.Policies) == 0 || !terms.OpensAt.Before(terms.ClosesAt) || !api.now().Before(terms.ClosesAt) {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid budget, policies or dates")
	}
	for _, rule := range terms.Policies {
		if _, ok := cents(rule.GrantAmount); !ok || !validRange(rule.DamageLevelFrom, rule.DamageLevelTo) ||
			!validRange(rule.AgeFrom, rule.AgeTo) || (rule.Sex != "" && rule.Sex != "female" && rule.Sex != "male") {
			return echo.NewHTTPError(http.StatusBadRequest, "invalid policy")
		}
	}

	api.mu.Lock()
	defer api.mu.Unlock()
	p, ok := api.data.Projects[terms.ProjectID]
	if !ok {
		return echo.NewHTTPError(http.StatusNotFound, "project not found")
	}
	if terms.OpensAt.Before(p.OpensAt) || terms.ClosesAt.After(p.ClosesAt) {
		return echo.NewHTTPError(http.StatusBadRequest, "donation dates must be within the project")
	}
	eligible := api.plan(p, terms.Policies)
	total := sum(eligible)
	detail := donationDetail{
		DonationRequest: terms, EligibleNumber: len(eligible), PlannedBudget: decimal(total), UsedBudget: "0.00",
	}
	if total > budget {
		return c.JSON(http.StatusConflict, struct {
			donationDetail
			Message string `json:"message"`
		}{detail, "budget cannot cover the eligible residents"})
	}
	if c.QueryParam("preview") == "true" {
		return c.JSON(http.StatusOK, detail)
	}
	fund := donation{ID: opaqueID("donation"), DonationRequest: terms}
	if err := api.change(func() { api.reserve(p, fund, eligible) }); err != nil {
		return err
	}
	detail.ID = fund.ID
	detail.UsedBudget = detail.PlannedBudget
	return c.JSON(http.StatusCreated, detail)
}

func (api *API) getDonation(c echo.Context) error {
	owner := staffID(c)
	if owner == "" {
		return echo.NewHTTPError(http.StatusUnauthorized, "donor authentication required")
	}
	api.mu.Lock()
	defer api.mu.Unlock()
	fund, ok := api.data.Donations[c.Param("donation_id")]
	if !ok || (fund.DonorID != owner && !(fund.DonorID == poolID && owner == municipalityID)) {
		return echo.NewHTTPError(http.StatusNotFound, "donation not found")
	}
	detail := donationDetail{
		DonationRequest: fund.DonationRequest, ID: fund.ID, EligibleNumber: fund.PlannedCount,
		PlannedBudget: decimal(fund.PlannedCents),
	}
	var used int64
	for _, a := range api.data.Allocations {
		if a.DonationID == fund.ID && a.Status != failed {
			amount, _ := cents(a.Amount)
			used += amount
			if a.Results[settlement.Create].Status == settlement.Succeeded {
				detail.DonatedNumber++
			}
		}
	}
	detail.UsedBudget = decimal(used)
	return c.JSON(http.StatusOK, detail)
}
