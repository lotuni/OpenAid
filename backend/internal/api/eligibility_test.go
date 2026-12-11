package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/kasa-kasa-kasa/ft_xrpl2026/backend/internal/settlement"
)

type recordedCreates struct {
	*settlement.Mock
	mu           sync.Mutex
	destinations []string
}

func (s *recordedCreates) CreateEscrow(ctx context.Context, grant settlement.Grant) (settlement.Result, error) {
	s.mu.Lock()
	s.destinations = append(s.destinations, grant.RecipientWallet)
	s.mu.Unlock()
	return s.Mock.CreateEscrow(ctx, grant)
}

func (s *recordedCreates) requireDestinations(t *testing.T, want ...string) {
	t.Helper()
	s.mu.Lock()
	defer s.mu.Unlock()
	if !slices.Equal(s.destinations, want) {
		t.Fatalf("EscrowCreate called for %v, want %v", s.destinations, want)
	}
}

func eligibilityFixture(t *testing.T) (*API, *recordedCreates) {
	t.Helper()
	clock := func() time.Time { return time.Date(2026, 12, 11, 1, 0, 0, 0, time.UTC) }
	recorder := &recordedCreates{Mock: settlement.NewMock(clock)}
	server := httptest.NewServer(settlement.Handler(recorder))
	t.Cleanup(server.Close)
	client, err := settlement.NewHTTPClient(server.URL, "")
	if err != nil {
		t.Fatal(err)
	}
	a, err := newTestAPI(clock, client, "")
	if err != nil {
		t.Fatal(err)
	}
	return a, recorder
}

func TestEmergencyEscrowUsesFloodBulletinAndInundationPolygon(t *testing.T) {
	a, recorder := eligibilityFixture(t)
	// The pool can cover just one award.
	source := a.sources[poolID]
	source.BudgetCents = 2500
	a.sources[poolID] = source
	request(t, a, http.MethodPost, "/demo/flood/replay", municipalityID, nil, http.StatusCreated)
	request(t, a, http.MethodPost, "/demo/flood/replay", municipalityID, nil, http.StatusOK)
	event := a.data.Disasters[emergencyFloodDisasterID]
	wantTime := time.Date(2019, 10, 13, 0, 0, 0, 0, time.UTC)
	if event.EventID != "830304006400" || !event.ObservedAt.Equal(wantTime) {
		t.Fatalf("expected the archived Iruma bulletin, got %+v", event)
	}
	assessments := a.data.Assessments[emergencyFloodDisasterID]
	if got := assessments["resident-a"]; got.DamageLevel != emergencyMinimumDamage || got.InundationFeature != 418 || got.LocationPrecision != residencePrecision {
		t.Fatalf("resident A should match the GSI inundation feature: %+v", got)
	}
	// The nearby houses share a postal code, but B is outside the inundation estimate.
	if assessments["resident-a"].PostalCode == "" || assessments["resident-a"].PostalCode != assessments["resident-b"].PostalCode {
		t.Fatal("the two demo houses must have the same postal code")
	}
	if got := assessments["resident-b"]; got.DamageLevel != 0 || got.InundationFeature != 0 {
		t.Fatalf("resident B should be excluded by the GeoJSON hole: %+v", got)
	}
	if len(a.data.Allocations) != 1 || a.data.Allocations[0].ResidentID != "resident-a" {
		t.Fatalf("allocations must contain only the resident in the inundation area: %+v", a.data.Allocations)
	}
	reconcileFlow(t, a)
	reconcileFlow(t, a)
	recorder.requireDestinations(t, "demo-resident-a")
}

func TestDonationEscrowRequiresAllConfiguredEligibilityConditions(t *testing.T) {
	a, recorder := eligibilityFixture(t)
	request(t, a, http.MethodPost, "/demo/flood/replay", municipalityID, nil, http.StatusCreated)
	const disasterID = "disaster_arakawa_flood"
	for _, person := range []struct {
		id          string
		damage, age int
		sex         string
	}{
		{"below-minimum", 1, 42, "female"},
		{"wrong-sex", 2, 42, "male"},
		{"too-young", 2, 39, "female"},
		{"too-old", 2, 51, "female"},
		{"at-minimum-age", 3, 40, "female"},
		{"at-maximum-age", 2, 50, "female"},
	} {
		a.residents[person.id] = resident{ID: person.id, Wallet: "demo-" + person.id, Age: person.age, Sex: person.sex}
		a.data.Assessments[disasterID][person.id] = assessment{DamageLevel: person.damage, LocationPrecision: residencePrecision, InundationFeature: 418}
	}
	at := a.now()
	p := readJSON[project](t, request(t, a, http.MethodPost, "/projects", municipalityID, project{
		DisasterIDs: []string{disasterID}, Name: "対象者限定支援", CreatorID: municipalityID,
		OpensAt: at, ClosesAt: at.Add(time.Hour),
	}, http.StatusCreated))
	minimumDamage, minimumAge, maximumAge := 2, 40, 50
	fund := readJSON[donationDetail](t, request(t, a, http.MethodPost, "/donations", municipalityID, DonationRequest{
		ProjectID: p.ID, DonorID: municipalityID, Budget: "3.00", OpensAt: at, ClosesAt: p.ClosesAt,
		Policies: []policy{{GrantAmount: "1.00", DamageLevelFrom: &minimumDamage, AgeFrom: &minimumAge, AgeTo: &maximumAge, Sex: "female"}},
	}, http.StatusCreated))
	var residents []string
	for _, grant := range a.data.Allocations {
		if grant.DonationID == fund.ID {
			residents = append(residents, grant.ResidentID)
		}
	}
	if want := []string{"at-maximum-age", "at-minimum-age", "resident-a"}; !slices.Equal(residents, want) {
		t.Fatalf("allocated to %v, want %v", residents, want)
	}
	reconcileFlow(t, a)
	reconcileFlow(t, a)
	// The first call is the emergency award. The remaining three belong to the donation.
	recorder.requireDestinations(t, "demo-resident-a", "demo-at-maximum-age", "demo-at-minimum-age", "demo-resident-a")
}
