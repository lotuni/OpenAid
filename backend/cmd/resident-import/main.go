package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/kasa-kasa-kasa/ft_xrpl2026/backend/internal/residents"
)

func main() {
	input := flag.String("file", "demo-residents.json", "JSON file with resident IDs, postal codes, and optional home coordinates")
	ifEmpty := flag.Bool("if-empty", false, "seed only an empty resident table")
	kawagoeDemo := flag.Bool("kawagoe-demo", false, "seed the Kawagoe demonstration population")
	kawagoeSample := flag.Int("kawagoe-sample", 0, "seed a Kawagoe sample of this size, including residents A and B")
	flag.Parse()
	if err := run(*input, *ifEmpty, *kawagoeDemo, *kawagoeSample); err != nil {
		log.Fatal(err)
	}
}

func run(input string, ifEmpty, kawagoeDemo bool, kawagoeSample int) error {
	if kawagoeSample != 0 && (kawagoeDemo || kawagoeSample < 2 || kawagoeSample >= kawagoeTotal) {
		return fmt.Errorf("-kawagoe-sample requires a size in [2, %d) and cannot be combined with -kawagoe-demo", kawagoeTotal)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	db, err := residents.Open(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		return err
	}
	defer db.Close()
	if ifEmpty || kawagoeSample > 0 {
		// Initialize the schema so an existing demo can restart without downloads.
		if err := residents.Save(ctx, db, nil, nil, true); err != nil {
			return err
		}
		var populated bool
		if err := db.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM residents)").Scan(&populated); err != nil {
			return err
		}
		if populated {
			log.Print("using existing PostgreSQL residents")
			return nil
		}
	}
	file, err := os.Open(input)
	if err != nil {
		return err
	}
	defer file.Close()
	profiles, err := residents.ReadProfiles(file)
	if err != nil {
		return err
	}
	if kawagoeDemo || kawagoeSample > 0 {
		population, areas, err := kawagoePopulation(profiles)
		if err != nil {
			return err
		}
		if kawagoeSample > 0 {
			profiles, areas := sampleKawagoe(profiles, population, areas, kawagoeSample)
			if err := residents.Save(ctx, db, profiles, areas, true); err != nil {
				return err
			}
			log.Printf("imported the Kawagoe sample of %d residents across %d postal areas", len(profiles), len(areas))
			return nil
		}
		if err := residents.SaveDemoPopulation(ctx, db, profiles, areas, population, ifEmpty); err != nil {
			return err
		}
		log.Printf("imported the Kawagoe demo population of %d residents", kawagoeTotal)
		return nil
	}
	areas, err := residents.Resolve(ctx, &http.Client{Timeout: 25 * time.Second}, profiles)
	if err != nil {
		return err
	}
	if err := residents.Save(ctx, db, profiles, areas, ifEmpty); err != nil {
		return err
	}
	log.Printf("loaded %d residents and %d postal areas into PostgreSQL", len(profiles), len(areas))
	return nil
}
