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

func TestMixedPostalAreaDoesNotCreateAnEmergencyGrant(t *testing.T) {
	// The archived example points straddle the mapped inundation area.
	a, _ := eligibilityFixture(t)
	home := a.residents["resident-a"]
	home.Points = append(home.Points, a.residents["resident-b"].Points...)
	a.residents[home.ID] = home

	request(t, a, "POST", "/demo/flood/replay", municipalityID, nil, 201)
	result := a.data.Assessments[emergencyFloodDisasterID][home.ID]
	if !result.LocationUncertain || result.PostalCode != home.PostalCode || result.LocationPrecision != "postal_area" {
		t.Fatalf("expected a recorded uncertain postal area, got %+v", result)
	}
	if len(a.data.Allocations) != 0 {
		t.Fatalf("uncertain location created %d grant(s)", len(a.data.Allocations))
	}
}
