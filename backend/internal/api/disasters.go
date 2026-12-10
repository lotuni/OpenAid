package api

import (
	_ "embed"
	"encoding/json"
	"net/http"
	"slices"
	"time"

	"github.com/labstack/echo/v4"
)

//go:embed fixtures/arakawa-flood.json
var arakawaFlood []byte

type inundation struct {
	MinLatitude  float64 `json:"min_latitude"`
	MaxLatitude  float64 `json:"max_latitude"`
	MinLongitude float64 `json:"min_longitude"`
	MaxLongitude float64 `json:"max_longitude"`
}

type disaster struct {
	ID         string    `json:"id"`
	EventID    string    `json:"event_id"`
	Name       string    `json:"name"`
	Region     string    `json:"region"`
	ObservedAt time.Time `json:"observed_at"`
}

type assessment struct {
	Address         string
	Latitude        float64
	Longitude       float64
	EstimatedBounds inundation
	EventID         string
	ObservedAt      time.Time
	AssessedAt      time.Time
	DamageLevel     int
}

type project struct {
	ID          string    `json:"id"`
	DisasterIDs []string  `json:"disaster_ids"`
	Name        string    `json:"name"`
	CreatorID   string    `json:"creator_id"`
	OpensAt     time.Time `json:"opens_at"`
	ClosesAt    time.Time `json:"closes_at"`
}

func (api *API) replayFlood(c echo.Context) error {
	if staffID(c) != municipalityID {
		return echo.NewHTTPError(http.StatusUnauthorized, "municipal authentication required")
	}
	var bulletin struct {
		disaster
		Bounds inundation `json:"estimated_inundation"`
	}
	if err := json.Unmarshal(arakawaFlood, &bulletin); err != nil {
		return err
	}
	api.mu.Lock()
	defer api.mu.Unlock()
	const projectID = "project_arakawa_emergency"
	if existing, found := api.data.Disasters[bulletin.ID]; found {
		return c.JSON(http.StatusOK, map[string]any{"disaster": existing, "project": api.data.Projects[projectID]})
	}
	if api.availableBudget(poolID) < int64(len(api.residents))*2500 {
		return echo.NewHTTPError(http.StatusConflict, "emergency pool cannot cover the demo grants")
	}
	at := api.now()
	p := project{
		ID: projectID, DisasterIDs: []string{bulletin.ID}, Name: bulletin.Name + "・緊急支援",
		CreatorID: poolID, OpensAt: at, ClosesAt: at.Add(24 * time.Hour),
	}
	assessments := make(map[string]assessment)
	for _, person := range api.residents {
		level := 0
		b := bulletin.Bounds
		if person.Latitude >= b.MinLatitude && person.Latitude <= b.MaxLatitude &&
			person.Longitude >= b.MinLongitude && person.Longitude <= b.MaxLongitude {
			level = 2
		}
		assessments[person.ID] = assessment{
			Address: person.Address, Latitude: person.Latitude, Longitude: person.Longitude,
			EstimatedBounds: b, EventID: bulletin.EventID, ObservedAt: bulletin.ObservedAt,
			AssessedAt: at, DamageLevel: level,
		}
	}
	fund := donation{
		ID: "donation_arakawa_pool",
		DonationRequest: DonationRequest{
			ProjectID: projectID, DonorID: poolID, Budget: decimal(api.sources[poolID].BudgetCents),
			Policies: []policy{{GrantAmount: "25.00"}}, OpensAt: at, ClosesAt: p.ClosesAt,
		},
	}
	if err := api.change(func() {
		api.data.Disasters[bulletin.ID] = bulletin.disaster
		api.data.Projects[p.ID] = p
		api.data.Assessments[bulletin.ID] = assessments
		api.reserve(p, fund, api.plan(p, fund.Policies))
	}); err != nil {
		return err
	}
	return c.JSON(http.StatusCreated, map[string]any{"disaster": bulletin.disaster, "project": p})
}

func (api *API) listDisasters(c echo.Context) error {
	api.mu.Lock()
	defer api.mu.Unlock()
	region := c.QueryParam("region")
	items := make([]disaster, 0)
	for _, item := range api.data.Disasters {
		if region == "" || region == item.Region {
			items = append(items, item)
		}
	}
	return c.JSON(http.StatusOK, map[string]any{"items": items})
}

func (api *API) listProjects(c echo.Context) error {
	api.mu.Lock()
	defer api.mu.Unlock()
	id := c.Param("disaster_id")
	if _, ok := api.data.Disasters[id]; !ok {
		return echo.NewHTTPError(http.StatusNotFound, "disaster not found")
	}
	at := api.now()
	items := make([]project, 0)
	for _, p := range api.data.Projects {
		if slices.Contains(p.DisasterIDs, id) && !at.Before(p.OpensAt) && at.Before(p.ClosesAt) {
			items = append(items, p)
		}
	}
	slices.SortFunc(items, func(a, b project) int { return a.OpensAt.Compare(b.OpensAt) })
	return c.JSON(http.StatusOK, map[string]any{"items": items})
}

func (api *API) createProject(c echo.Context) error {
	if staffID(c) != municipalityID {
		return echo.NewHTTPError(http.StatusUnauthorized, "municipal authentication required")
	}
	var p project
	if err := c.Bind(&p); err != nil || p.CreatorID != municipalityID || p.Name == "" ||
		len(p.DisasterIDs) == 0 || p.OpensAt.IsZero() || !p.OpensAt.Before(p.ClosesAt) || !api.now().Before(p.ClosesAt) {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid project terms")
	}

	api.mu.Lock()
	defer api.mu.Unlock()
	for _, id := range p.DisasterIDs {
		if _, ok := api.data.Disasters[id]; !ok {
			return echo.NewHTTPError(http.StatusBadRequest, "unknown disaster_id")
		}
	}
	p.ID = opaqueID("project")
	if err := api.change(func() { api.data.Projects[p.ID] = p }); err != nil {
		return err
	}
	return c.JSON(http.StatusCreated, p)
}
