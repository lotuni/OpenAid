package main

import (
	_ "embed"
	"encoding/json"
	"fmt"

	"github.com/kasa-kasa-kasa/ft_xrpl2026/backend/internal/residents"
)

//go:embed kawagoe-population.json
var kawagoeData []byte

const kawagoeTotal = 353_163
const kamodaPostalCode = "3500844"

func kawagoePopulation(examples []residents.Profile) ([]residents.DemoPopulationArea, map[string]residents.Area, error) {
	if len(examples) != 2 {
		return nil, nil, fmt.Errorf("Kawagoe seed requires the two Kamoda demo residents")
	}
	var towns []struct {
		Name       string     `json:"name"`
		PostalCode string     `json:"postal_code"`
		PostalTown string     `json:"postal_town"`
		Population int        `json:"population"`
		Male       int        `json:"male"`
		Center     [2]float64 `json:"center"`
	}
	if err := json.Unmarshal(kawagoeData, &towns); err != nil {
		return nil, nil, fmt.Errorf("read Kawagoe population: %w", err)
	}
	remaining := make(map[string]bool, len(examples))
	for _, example := range examples {
		if example.PostalCode != kamodaPostalCode || (example.ID != "resident-a" && example.ID != "resident-b") {
			return nil, nil, fmt.Errorf("Kawagoe seed requires resident-a and resident-b in Kamoda")
		}
		remaining[example.ID] = example.Sex == "male"
	}
	areas := make(map[string]residents.Area)
	population := make([]residents.DemoPopulationArea, 0, len(towns))
	first := 1
	for _, town := range towns {
		count, male := town.Population, town.Male
		if town.Name == "鴨田" && town.PostalCode == kamodaPostalCode {
			count -= len(remaining)
			for _, isMale := range remaining {
				if isMale {
					male--
				}
			}
			clear(remaining)
		}
		if count <= 0 || male < 0 || male > count {
			return nil, nil, fmt.Errorf("invalid population for %s", town.Name)
		}
		area := areas[town.PostalCode]
		area.Address = "埼玉県川越市" + town.PostalTown
		area.Points = append(area.Points, residents.Point{Longitude: town.Center[0], Latitude: town.Center[1]})
		areas[town.PostalCode] = area
		population = append(population, residents.DemoPopulationArea{
			PostalCode: town.PostalCode, First: first, Count: count, Male: male,
		})
		first += count
	}
	if len(remaining) != 0 || first-1+len(examples) != kawagoeTotal {
		return nil, nil, fmt.Errorf("invalid Kawagoe population total")
	}
	return population, areas, nil
}
