package api

import (
	"maps"
	"net/http"
	"slices"
	"time"

	"github.com/labstack/echo/v4"
)

const (
	emergencyFloodDonationID = "donation_arakawa_pool"
	emergencyFloodDisasterID = "disaster_arakawa_flood"
	emergencyFloodProjectID  = "project_arakawa_emergency"
	emergencyMinimumDamage   = 2
)

// ineligibleEmergencyGrant checks allocations persisted before the flood
// donation required a minimum damage level. Callers hold api.mu.
func (api *API) ineligibleEmergencyGrant(a *allocation) bool {
	if a.DonationID != emergencyFloodDonationID {
		return false
	}
	damage, ok := api.data.Assessments[emergencyFloodDisasterID][a.ResidentID]
	return !ok || damage.DamageLevel < emergencyMinimumDamage
}

type inundation struct {
	MinLatitude  float64 `json:"min_latitude"`
	MaxLatitude  float64 `json:"max_latitude"`
	MinLongitude float64 `json:"min_longitude"`
	MaxLongitude float64 `json:"max_longitude"`
}

type disaster struct {
	ID                      string    `json:"id"`
	EventID                 string    `json:"event_id"`
	Name                    string    `json:"name"`
	Region                  string    `json:"region"`
	ObservedAt              time.Time `json:"observed_at"`
	AssessmentStatus        string    `json:"assessment_status,omitempty"`
	BulletinURL             string    `json:"bulletin_url,omitempty"`
	FloodConfirmedThrough   time.Time `json:"flood_confirmed_through,omitzero"`
	InundationSource        string    `json:"inundation_source,omitempty"`
	InundationDownload      string    `json:"inundation_download,omitempty"`
	InundationObservedAt    time.Time `json:"inundation_observed_at,omitzero"`
	InundationArchiveMember string    `json:"inundation_archive_member,omitempty"`
	InundationEvidence      []string  `json:"inundation_evidence,omitempty"`
}

type assessment struct {
	Address           string
	PostalCode        string      `json:",omitempty"`
	LocationPrecision string      `json:",omitempty"`
	LocationUncertain bool        `json:",omitempty"`
	Latitude          float64     `json:",omitempty"` // Legacy point-based assessments.
	Longitude         float64     `json:",omitempty"` // Legacy point-based assessments.
	EstimatedBounds   *inundation `json:",omitempty"` // Legacy rectangle-based assessments.
	InundationFeature int         `json:",omitempty"` // First covered representative point's feature.
	EventID           string
	ObservedAt        time.Time
	AssessedAt        time.Time
	DamageLevel       int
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
	replay, err := loadDemoFlood()
	if err != nil {
		return err
	}
	bulletin := replay.bulletin
	api.mu.Lock()
	defer api.mu.Unlock()
	if existing, found := api.data.Disasters[bulletin.ID]; found {
		return c.JSON(http.StatusOK, map[string]any{"disaster": existing, "project": api.data.Projects[emergencyFloodProjectID]})
	}
	p, err := api.startFloodSupport(bulletin, replay.area, emergencyFloodProjectID, emergencyFloodDonationID)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusCreated, map[string]any{"disaster": bulletin, "project": p})
}

func assessResidence(person resident, area floodArea) assessment {
	result := assessment{Address: person.Address, PostalCode: person.PostalCode, LocationPrecision: "postal_area"}
	if len(person.Points) == 0 {
		result.LocationUncertain = true
		return result
	}
	first := person.Points[0]
	feature := area.featureAt(position{first.Longitude, first.Latitude})
	for _, point := range person.Points[1:] {
		covered := area.featureAt(position{point.Longitude, point.Latitude}) != 0
		if covered != (feature != 0) {
			result.LocationUncertain = true
			return result
		}
	}
	if feature != 0 {
		result.InundationFeature = feature
		result.DamageLevel = emergencyMinimumDamage
	}
	return result
}

// startFloodSupport commits assessments, the project, and budget reservations together.
// Callers hold api.mu and ensure this disaster has no emergency project.
func (api *API) startFloodSupport(bulletin disaster, area floodArea, projectID, donationID string) (project, error) {
	at := api.now()
	p := project{
		ID: projectID, DisasterIDs: []string{bulletin.ID}, Name: bulletin.Name + "・緊急支援",
		CreatorID: poolID, OpensAt: at, ClosesAt: at.Add(24 * time.Hour),
	}
	assessments := make(map[string]assessment)
	for _, person := range api.residents {
		assessment := assessResidence(person, area)
		assessment.EventID = bulletin.EventID
		assessment.ObservedAt = bulletin.ObservedAt
		assessment.AssessedAt = at
		assessments[person.ID] = assessment
	}
	minimumDamageLevel := emergencyMinimumDamage
	fund := donation{
		ID: donationID,
		DonationRequest: DonationRequest{
			ProjectID: projectID, DonorID: poolID, Budget: decimal(api.sources[poolID].BudgetCents),
			Policies: []policy{{GrantAmount: "25.00", DamageLevelFrom: &minimumDamageLevel}},
			OpensAt:  at, ClosesAt: p.ClosesAt,
		},
	}
	proposed := api.data
	proposed.Disasters = maps.Clone(api.data.Disasters)
	proposed.Assessments = maps.Clone(api.data.Assessments)
	proposed.Disasters[bulletin.ID] = bulletin
	proposed.Assessments[bulletin.ID] = assessments
	eligible := api.plan(proposed, p, fund.Policies)
	if sum(eligible) > api.availableBudget(poolID) {
		return project{}, echo.NewHTTPError(http.StatusConflict, "emergency pool cannot cover the eligible residents")
	}
	if err := api.change(func() {
		api.data.Disasters = proposed.Disasters
		api.data.Projects[p.ID] = p
		api.data.Assessments = proposed.Assessments
		api.reserve(p, fund, eligible)
	}); err != nil {
		return project{}, err
	}
	return p, nil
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
		d, ok := api.data.Disasters[id]
		if !ok {
			return echo.NewHTTPError(http.StatusBadRequest, "unknown disaster_id")
		}
		if d.AssessmentStatus == awaitingInundation || d.AssessmentStatus == floodCancelled {
			return echo.NewHTTPError(http.StatusConflict, "inundation assessment is unavailable")
		}
	}
	p.ID = opaqueID("project")
	if err := api.change(func() { api.data.Projects[p.ID] = p }); err != nil {
		return err
	}
	return c.JSON(http.StatusCreated, p)
}
