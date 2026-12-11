package main

import (
	"reflect"
	"testing"

	"github.com/kasa-kasa-kasa/ft_xrpl2026/backend/internal/residents"
)

func TestKawagoePopulation(t *testing.T) {
	examples := []residents.Profile{
		{ID: "resident-a", PostalCode: kamodaPostalCode, Age: 42, Sex: "female"},
		{ID: "resident-b", PostalCode: kamodaPostalCode, Age: 45, Sex: "male"},
	}
	population, postalAreas, err := kawagoePopulation(examples)
	if err != nil {
		t.Fatal(err)
	}
	counts := map[string]int{kamodaPostalCode: len(examples)}
	byDemo := map[residents.Demographics]int{}
	bySex := map[string]int{}
	for _, example := range examples {
		byDemo[residents.Demographics{Age: example.Age, Sex: example.Sex}]++
		bySex[example.Sex]++
	}
	next := 1
	for _, area := range population {
		if area.First != next {
			t.Fatalf("area %s starts at %d, want %d", area.PostalCode, area.First, next)
		}
		counts[area.PostalCode] += len(area.Residents)
		next += len(area.Residents)
		for _, demographics := range area.Residents {
			byDemo[demographics]++
			bySex[demographics.Sex]++
			if demographics.Sex == "unknown" && area.PostalCode != "3501101" {
				t.Errorf("unknown sex was recorded outside Matoba: %s", area.PostalCode)
			}
		}
	}
	if len(population) != 234 || len(postalAreas) != 152 || next-1+len(examples) != 353_163 {
		t.Fatalf("unexpected roster size: %d towns, %d postal areas, %d people", len(population), len(postalAreas), next-1+len(examples))
	}
	for code, want := range map[string]int{kamodaPostalCode: 1838, "3500848": 437, "3501101": 17_106, "3500043": 2922, "3501123": 3512} {
		if counts[code] != want {
			t.Errorf("postal code %s has %d residents, want %d", code, counts[code], want)
		}
	}
	for sex, want := range map[string]int{"male": 175322, "female": 177840, "unknown": 1} {
		if bySex[sex] != want {
			t.Errorf("%s total = %d, want %d", sex, bySex[sex], want)
		}
	}
	for group, want := range map[residents.Demographics]int{
		{Age: 0, Sex: "male"}:     976,
		{Age: 41, Sex: "unknown"}: 1,
		{Age: 100, Sex: "female"}: 150,
	} {
		if byDemo[group] != want {
			t.Errorf("age and sex %+v: %d residents, want %d", group, byDemo[group], want)
		}
	}
}

func TestKawagoeSample(t *testing.T) {
	examples := []residents.Profile{
		{ID: "resident-a", PostalCode: kamodaPostalCode, Age: 42, Sex: "female", Home: &residents.Point{Latitude: 35.944014, Longitude: 139.521265}},
		{ID: "resident-b", PostalCode: kamodaPostalCode, Age: 45, Sex: "male", Home: &residents.Point{Latitude: 35.943614, Longitude: 139.521265}},
	}
	population, areas, err := kawagoePopulation(examples)
	if err != nil {
		t.Fatal(err)
	}
	sample, postalAreas := sampleKawagoe(examples, population, areas, 1000)
	if len(sample) != 1000 || len(postalAreas) < 100 || !reflect.DeepEqual(sample[:2], examples) {
		t.Fatalf("unexpected sample: %d residents, %d postal areas", len(sample), len(postalAreas))
	}
	seen := make(map[string]bool, len(sample))
	for _, person := range sample {
		if seen[person.ID] || person.Home == nil || postalAreas[person.PostalCode].Address == "" {
			t.Fatalf("invalid sampled resident: %+v", person)
		}
		seen[person.ID] = true
	}
	repeated, _ := sampleKawagoe(examples, population, areas, 1000)
	if !reflect.DeepEqual(sample, repeated) {
		t.Fatal("the sample changed when generated a second time")
	}
}
