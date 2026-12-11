package main

import (
	"testing"

	"github.com/kasa-kasa-kasa/ft_xrpl2026/backend/internal/residents"
)

func TestKawagoePopulation(t *testing.T) {
	examples := []residents.Profile{
		{ID: "resident-a", PostalCode: kamodaPostalCode, Sex: "female"},
		{ID: "resident-b", PostalCode: kamodaPostalCode, Sex: "male"},
	}
	population, postalAreas, err := kawagoePopulation(examples)
	if err != nil {
		t.Fatal(err)
	}
	counts := map[string]int{kamodaPostalCode: len(examples)}
	next := 1
	for _, area := range population {
		if area.First != next {
			t.Fatalf("area %s starts at %d, want %d", area.PostalCode, area.First, next)
		}
		counts[area.PostalCode] += area.Count
		next += area.Count
	}
	if len(population) != 234 || len(postalAreas) != 152 || next-1+len(examples) != 353_163 {
		t.Fatalf("unexpected roster size: %d towns, %d postal areas, %d people", len(population), len(postalAreas), next-1+len(examples))
	}
	for code, want := range map[string]int{kamodaPostalCode: 1838, "3500848": 437, "3501101": 17_106, "3500043": 2922, "3501123": 3512} {
		if counts[code] != want {
			t.Errorf("postal code %s has %d residents, want %d", code, counts[code], want)
		}
	}
}
