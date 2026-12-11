package main

import (
	"context"
	"flag"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/kasa-kasa-kasa/ft_xrpl2026/backend/internal/residents"
)

func main() {
	input := flag.String("file", "demo-residents.json", "JSON file with resident IDs, postal codes, and optional home coordinates")
	ifEmpty := flag.Bool("if-empty", false, "seed only an empty resident table")
	flag.Parse()
	if err := run(*input, *ifEmpty); err != nil {
		log.Fatal(err)
	}
}

func run(input string, ifEmpty bool) error {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	db, err := residents.Open(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		return err
	}
	defer db.Close()
	if ifEmpty {
		// Initialize the schema so an existing demo can restart without downloads.
		if err := residents.Save(ctx, db, nil, nil, true); err != nil {
			return err
		}
		current, err := residents.Load(ctx, db)
		if err != nil {
			return err
		}
		if len(current) != 0 {
			log.Printf("using %d existing PostgreSQL residents", len(current))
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
