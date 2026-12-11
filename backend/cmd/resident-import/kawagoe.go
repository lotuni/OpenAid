package main

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"math/rand/v2"

	"github.com/kasa-kasa-kasa/ft_xrpl2026/backend/internal/residents"
)

//go:embed kawagoe-population.json
var kawagoeData []byte

//go:embed kawagoe-ages.json
var kawagoeAgeData []byte

const kawagoeTotal = 353_163
const kamodaPostalCode = "3500844"
const oldestAgeGroup = 100

var reportedSexes = [...]string{"male", "female", "unknown"}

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
		Unknown    int        `json:"unknown"`
		Center     [2]float64 `json:"center"`
	}
	if err := json.Unmarshal(kawagoeData, &towns); err != nil {
		return nil, nil, fmt.Errorf("read Kawagoe population: %w", err)
	}
	remaining := make(map[string]string, len(examples))
	for _, example := range examples {
		if example.PostalCode != kamodaPostalCode || (example.ID != "resident-a" && example.ID != "resident-b") {
			return nil, nil, fmt.Errorf("Kawagoe seed requires resident-a and resident-b in Kamoda")
		}
		remaining[example.ID] = example.Sex
	}
	random := rand.New(rand.NewPCG(20261201, 1))
	ages, err := kawagoeAges(examples, random)
	if err != nil {
		return nil, nil, err
	}

	areas := make(map[string]residents.Area)
	population := make([]residents.DemoPopulationArea, 0, len(towns))
	first := 1
	for _, town := range towns {
		counts := map[string]int{
			"male": town.Male, "female": town.Population - town.Male - town.Unknown, "unknown": town.Unknown,
		}
		if town.Name == "鴨田" && town.PostalCode == kamodaPostalCode {
			for _, sex := range remaining {
				counts[sex]--
			}
			clear(remaining)
		}
		people := make([]residents.Demographics, 0, town.Population)
		for _, sex := range reportedSexes {
			count := counts[sex]
			if count < 0 || count > len(ages[sex]) {
				return nil, nil, fmt.Errorf("invalid %s population for %s", sex, town.Name)
			}
			for _, age := range ages[sex][:count] {
				people = append(people, residents.Demographics{Age: age, Sex: sex})
			}
			ages[sex] = ages[sex][count:]
		}
		random.Shuffle(len(people), func(i, j int) { people[i], people[j] = people[j], people[i] })
		area := areas[town.PostalCode]
		area.Address = "埼玉県川越市" + town.PostalTown
		center := residents.Point{Longitude: town.Center[0], Latitude: town.Center[1]}
		area.Points = append(area.Points, center)
		areas[town.PostalCode] = area
		population = append(population, residents.DemoPopulationArea{
			PostalCode: town.PostalCode, First: first, Center: center, Residents: people,
		})
		first += len(people)
	}
	if len(remaining) != 0 || first-1+len(examples) != kawagoeTotal {
		return nil, nil, fmt.Errorf("invalid Kawagoe population total")
	}
	return population, areas, nil
}

func sampleKawagoe(examples []residents.Profile, population []residents.DemoPopulationArea, areas map[string]residents.Area, size int) ([]residents.Profile, map[string]residents.Area) {
	profiles := make([]residents.Profile, 0, size)
	profiles = append(profiles, examples...)
	usedAreas := make(map[string]residents.Area)
	for _, person := range examples {
		usedAreas[person.PostalCode] = areas[person.PostalCode]
	}
	// Pick one resident from each of the equal-sized blocks of the population
	// ordered by town. This spreads selections in proportion to town population.
	random := rand.New(rand.NewPCG(20261201, 2))
	slots, pool := size-len(examples), kawagoeTotal-len(examples)
	townIndex := 0
	for i := range slots {
		start := int(int64(i) * int64(pool) / int64(slots))
		end := int(int64(i+1) * int64(pool) / int64(slots))
		number := start + random.IntN(end-start) + 1
		for number >= population[townIndex].First+len(population[townIndex].Residents) {
			townIndex++
		}
		town := population[townIndex]
		person := town.Residents[number-town.First]
		id := fmt.Sprintf("resident-kawagoe-%06d", number)
		// These are scenario coordinates near each town's published representative point.
		home := residents.Point{
			Latitude:  town.Center.Latitude + (random.Float64()-0.5)*0.0004,
			Longitude: town.Center.Longitude + (random.Float64()-0.5)*0.0004,
		}
		profiles = append(profiles, residents.Profile{
			ID: id, Wallet: "demo-" + id, PostalCode: town.PostalCode,
			Age: person.Age, Sex: person.Sex, Home: &home,
		})
		usedAreas[town.PostalCode] = areas[town.PostalCode]
	}
	return profiles, usedAreas
}

// kawagoeAges shuffles citywide age distributions within each reported sex.
// The demo residents with fixed ages consume their own places in the totals.
func kawagoeAges(examples []residents.Profile, random *rand.Rand) (map[string][]int, error) {
	var groups []struct {
		Age     int `json:"age"`
		Male    int `json:"male"`
		Female  int `json:"female"`
		Unknown int `json:"unknown"`
	}
	if err := json.Unmarshal(kawagoeAgeData, &groups); err != nil {
		return nil, fmt.Errorf("read Kawagoe age distribution: %w", err)
	}
	if len(groups) != oldestAgeGroup+1 {
		return nil, fmt.Errorf("incomplete Kawagoe age distribution")
	}
	ages := make(map[string][]int, len(reportedSexes))
	total := 0
	for i, group := range groups {
		if group.Age != i {
			return nil, fmt.Errorf("expected age group %d, got %d", i, group.Age)
		}
		counts := map[string]int{"male": group.Male, "female": group.Female, "unknown": group.Unknown}
		for _, example := range examples {
			if min(example.Age, oldestAgeGroup) == group.Age {
				counts[example.Sex]--
			}
		}
		for _, sex := range reportedSexes {
			count := counts[sex]
			if count < 0 {
				return nil, fmt.Errorf("invalid %s population at age %d", sex, group.Age)
			}
			for range count {
				ages[sex] = append(ages[sex], group.Age)
			}
			total += count
		}
	}
	if total+len(examples) != kawagoeTotal {
		return nil, fmt.Errorf("invalid Kawagoe age distribution total")
	}
	for _, sex := range reportedSexes {
		values := ages[sex]
		random.Shuffle(len(values), func(i, j int) { values[i], values[j] = values[j], values[i] })
	}
	return ages, nil
}
