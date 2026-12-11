package api

import (
	_ "embed"
	"encoding/json"
	"testing"
	"time"

	"github.com/kasa-kasa-kasa/ft_xrpl2026/backend/internal/settlement"
)

//go:embed fixtures/test-residents.json
var testResidentData []byte

func testResidents() map[string]resident {
	var profiles []resident
	if err := json.Unmarshal(testResidentData, &profiles); err != nil {
		panic(err)
	}
	result := make(map[string]resident, len(profiles))
	for _, profile := range profiles {
		result[profile.ID] = profile
	}
	return result
}

func newTestDemo(now func() time.Time, path string) (*API, error) {
	return NewDemo(now, path, testResidents())
}

func newTestAPI(now func() time.Time, settlement settlement.Service, path string) (*API, error) {
	return newAPI(now, settlement, path, testResidents())
}

func TestMissingHomeDoesNotCreateAnEmergencyGrant(t *testing.T) {
	a, _ := eligibilityFixture(t)
	home := a.residents["resident-a"]
	home.Home = nil
	a.residents[home.ID] = home

	request(t, a, "POST", "/demo/flood/replay", municipalityID, nil, 201)
	result := a.data.Assessments[emergencyFloodDisasterID][home.ID]
	if !result.LocationUncertain || result.PostalCode != home.PostalCode {
		t.Fatalf("expected a recorded uncertain location, got %+v", result)
	}
	if len(a.data.Allocations) != 0 {
		t.Fatalf("uncertain location created %d grant(s)", len(a.data.Allocations))
	}
}

func TestHomeOnInundationBoundaryOrInAHole(t *testing.T) {
	person := testResidents()["resident-a"]
	home := position{person.Home.Longitude, person.Home.Latitude}
	x, y := home[0], home[1]
	outer := []position{{x, y}, {x + 1, y}, {x + 1, y + 1}, {x, y + 1}, {x, y}}
	result := assessResidence(person, floodArea{{polygon{outer}}})
	if !result.LocationUncertain || result.InundationFeature != 0 || result.DamageLevel != 0 {
		t.Fatalf("home on the boundary was not held for review: %+v", result)
	}

	outer = []position{{x - 2, y - 2}, {x + 2, y - 2}, {x + 2, y + 2}, {x - 2, y + 2}, {x - 2, y - 2}}
	hole := []position{{x - 1, y - 1}, {x + 1, y - 1}, {x + 1, y + 1}, {x - 1, y + 1}, {x - 1, y - 1}}
	result = assessResidence(person, floodArea{{polygon{outer, hole}}})
	if result.LocationUncertain || result.InundationFeature != 0 || result.DamageLevel != 0 {
		t.Fatalf("home in a hole was not classified as outside: %+v", result)
	}
}

func TestOldPostalAssessmentCannotAllocateNewGrant(t *testing.T) {
	a, _ := eligibilityFixture(t)
	request(t, a, "POST", "/demo/flood/replay", municipalityID, nil, 201)
	damage := a.data.Assessments[emergencyFloodDisasterID]["resident-a"]
	damage.LocationPrecision = "postal_area"
	a.data.Assessments[emergencyFloodDisasterID]["resident-a"] = damage
	project := a.data.Projects[emergencyFloodProjectID]
	preview := readJSON[donationDetail](t, request(t, a, "POST", "/donations?preview=true", municipalityID, DonationRequest{
		ProjectID: project.ID, DonorID: municipalityID, Budget: "10.00", OpensAt: project.OpensAt, ClosesAt: project.ClosesAt,
		Policies: []policy{{GrantAmount: "10.00"}},
	}, 200))
	if preview.EligibleNumber != 0 {
		t.Fatalf("legacy postal assessment made a resident eligible: %+v", preview)
	}
}
