package api

import (
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/kasa-kasa-kasa/ft_xrpl2026/backend/internal/residents"
)

func TestSmallKawagoeFloodDemo(t *testing.T) {
	file, err := os.Open("../../demo-residents-small.json")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	profiles, err := residents.ReadProfiles(file)
	if err != nil {
		t.Fatal(err)
	}
	roster := make(map[string]residents.Profile, len(profiles))
	for _, person := range profiles {
		roster[person.ID] = person
	}
	if len(roster) != 4 {
		t.Fatalf("expected four residents, got %d", len(roster))
	}
	at := time.Date(2026, 12, 11, 1, 0, 0, 0, time.UTC)
	a, err := NewDemo(func() time.Time { return at }, "", roster)
	if err != nil {
		t.Fatal(err)
	}
	request(t, a, http.MethodPost, "/demo/flood/replay", municipalityID, nil, http.StatusCreated)
	request(t, a, http.MethodPost, "/demo/flood/replay", municipalityID, nil, http.StatusOK)
	if len(a.data.Allocations) != 2 {
		t.Fatalf("expected two allocations: %+v", a.data.Assessments[emergencyFloodDisasterID])
	}
	reconcileFlow(t, a)
	reconcileFlow(t, a)
	readGrants := func(id string) []Grant {
		return readJSON[struct{ Items []Grant }](t, request(t, a, http.MethodGet, "/me/grants", id, nil, http.StatusOK)).Items
	}
	for _, id := range []string{"resident-b", "resident-kawagoe-228471"} {
		if grants := readGrants(id); len(grants) != 0 {
			t.Fatalf("resident %s outside the flooded area got %+v", id, grants)
		}
	}
	for _, id := range []string{"resident-a", "resident-kawagoe-350947"} {
		if grants := readGrants(id); len(grants) != 1 || grants[0].Amount != "25.00" || grants[0].Status != claimable {
			t.Fatalf("resident %s did not get a claimable 25.00 grant: %+v", id, grants)
		}
	}
	dashboard := func() donationDashboard {
		return readJSON[donationDashboard](t, request(t, a, http.MethodGet,
			"/donations/"+emergencyFloodDonationID+"/dashboard", municipalityID, nil, http.StatusOK))
	}
	if d := dashboard(); d.Budget != "100.00" || d.UsedBudget != "50.00" {
		t.Fatalf("expected 50.00 reserved out of 100.00: %+v", d)
	}
	grant := readGrants("resident-a")[0]
	request(t, a, http.MethodPost, "/accept", "resident-a", map[string]string{"grant_id": grant.ID}, http.StatusAccepted)
	reconcileFlow(t, a)
	reconcileFlow(t, a)
	at = grant.ClaimDeadline.Add(time.Second)
	reconcileFlow(t, a)
	reconcileFlow(t, a)
	if d := dashboard(); d.UsedBudget != "25.00" || d.Totals[received] != (dashboardTotal{1, "25.00"}) ||
		d.Totals["refunded"] != (dashboardTotal{1, "25.00"}) {
		t.Fatalf("expected one received and one refunded grant: %+v", d)
	}
}
