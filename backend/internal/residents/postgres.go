package residents

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"

	"github.com/lib/pq"
)

type Point struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

type Profile struct {
	ID         string `json:"id"`
	PostalCode string `json:"postal_code"`
	Address    string `json:"address"`
	Wallet     string `json:"wallet"`
	Age        int    `json:"age"`
	Sex        string `json:"sex"`
	Home       *Point `json:"home,omitempty"`
}

type Area struct {
	Address string
	Points  []Point
}

func Open(ctx context.Context, databaseURL string) (*sql.DB, error) {
	if databaseURL == "" {
		return nil, errors.New("DATABASE_URL is required")
	}
	db, err := sql.Open("postgres", databaseURL)
	if err != nil {
		return nil, errors.New("invalid PostgreSQL connection configuration")
	}
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("connect to PostgreSQL: %w", err)
	}
	return db, nil
}

func LoadFromEnvironment(ctx context.Context) (map[string]Profile, error) {
	db, err := Open(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		return nil, err
	}
	defer db.Close()
	profiles, err := Load(ctx, db)
	if err == nil && len(profiles) == 0 {
		return nil, errors.New("no PostgreSQL residents found (run resident-import first)")
	}
	return profiles, err
}

func Load(ctx context.Context, db *sql.DB) (map[string]Profile, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT r.id, r.postal_code, a.address, r.wallet, r.age, r.sex, h.latitude, h.longitude
		FROM residents r JOIN postal_areas a USING (postal_code)
		LEFT JOIN resident_homes h ON h.resident_id = r.id`)
	if err != nil {
		return nil, fmt.Errorf("read PostgreSQL residents (run resident-import first): %w", err)
	}
	defer rows.Close()

	residents := make(map[string]Profile)
	for rows.Next() {
		var p Profile
		var lat, lon sql.NullFloat64
		if err := rows.Scan(&p.ID, &p.PostalCode, &p.Address, &p.Wallet, &p.Age, &p.Sex, &lat, &lon); err != nil {
			return nil, err
		}
		if lat.Valid && lon.Valid {
			p.Home = &Point{Latitude: lat.Float64, Longitude: lon.Float64}
		}
		residents[p.ID] = p
	}
	return residents, rows.Err()
}

const schema = `
CREATE TABLE IF NOT EXISTS postal_areas (
    postal_code text PRIMARY KEY CHECK (postal_code ~ '^[0-9]{7}$'),
    address text NOT NULL CHECK (address <> ''),
    points jsonb NOT NULL CHECK (jsonb_typeof(points) = 'array' AND jsonb_array_length(points) > 0)
);
CREATE TABLE IF NOT EXISTS residents (
    id text PRIMARY KEY CHECK (id ~ '^[a-z0-9][a-z0-9-]*$'),
    postal_code text NOT NULL REFERENCES postal_areas(postal_code),
    wallet text NOT NULL CHECK (wallet <> ''),
    age integer NOT NULL CHECK (age BETWEEN 0 AND 150),
    sex text NOT NULL CHECK (sex IN ('female', 'male', 'unknown'))
);
DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM pg_constraint WHERE conrelid = 'residents'::regclass
            AND conname = 'residents_sex_check' AND pg_get_constraintdef(oid) NOT LIKE '%unknown%'
    ) THEN
        ALTER TABLE residents DROP CONSTRAINT residents_sex_check,
            ADD CONSTRAINT residents_sex_check CHECK (sex IN ('female', 'male', 'unknown'));
    END IF;
END $$;
CREATE TABLE IF NOT EXISTS resident_homes (
    resident_id text PRIMARY KEY REFERENCES residents(id) ON DELETE CASCADE,
    latitude double precision NOT NULL CHECK (latitude BETWEEN -90 AND 90),
    longitude double precision NOT NULL CHECK (longitude BETWEEN -180 AND 180),
    CHECK (latitude <> 0 OR longitude <> 0)
);`

func Save(ctx context.Context, db *sql.DB, profiles []Profile, areas map[string]Area, ifEmpty bool) error {
	return save(ctx, db, profiles, areas, nil, ifEmpty)
}

type DemoPopulationArea struct {
	PostalCode string
	First      int
	Center     Point
	Residents  []Demographics
}

type Demographics struct {
	Age int
	Sex string
}

func SaveDemoPopulation(ctx context.Context, db *sql.DB, examples []Profile, areas map[string]Area, population []DemoPopulationArea, ifEmpty bool) error {
	return save(ctx, db, examples, areas, population, ifEmpty)
}

func save(ctx context.Context, db *sql.DB, profiles []Profile, areas map[string]Area, population []DemoPopulationArea, ifEmpty bool) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock(1699308418)"); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, schema); err != nil {
		return err
	}
	if ifEmpty {
		var populated bool
		if err := tx.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM residents)").Scan(&populated); err != nil {
			return err
		}
		if populated {
			return tx.Commit()
		}
	}
	for code, area := range areas {
		points, err := json.Marshal(area.Points)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO postal_areas (postal_code, address, points) VALUES ($1, $2, $3::jsonb)
			ON CONFLICT (postal_code) DO UPDATE SET address = EXCLUDED.address, points = EXCLUDED.points`,
			code, area.Address, string(points)); err != nil {
			return fmt.Errorf("save postal area %s: %w", code, err)
		}
	}
	for _, p := range profiles {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO residents (id, postal_code, wallet, age, sex) VALUES ($1, $2, $3, $4, $5)
			ON CONFLICT (id) DO UPDATE SET postal_code = EXCLUDED.postal_code, wallet = EXCLUDED.wallet,
				age = EXCLUDED.age, sex = EXCLUDED.sex`, p.ID, p.PostalCode, p.Wallet, p.Age, p.Sex); err != nil {
			return fmt.Errorf("save resident %s: %w", p.ID, err)
		}
		if p.Home == nil {
			if _, err := tx.ExecContext(ctx, "DELETE FROM resident_homes WHERE resident_id = $1", p.ID); err != nil {
				return fmt.Errorf("clear home for resident %s: %w", p.ID, err)
			}
			continue
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO resident_homes (resident_id, latitude, longitude) VALUES ($1, $2, $3)
			ON CONFLICT (resident_id) DO UPDATE SET latitude = EXCLUDED.latitude, longitude = EXCLUDED.longitude`,
			p.ID, p.Home.Latitude, p.Home.Longitude); err != nil {
			return fmt.Errorf("save home for resident %s: %w", p.ID, err)
		}
	}
	for _, area := range population {
		ages := make([]int64, len(area.Residents))
		sexes := make([]string, len(area.Residents))
		for i, demographics := range area.Residents {
			ages[i] = int64(demographics.Age)
			sexes[i] = demographics.Sex
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO residents (id, postal_code, wallet, age, sex)
			SELECT id, $1, 'demo-' || id, age, sex
			FROM unnest($3::integer[], $4::text[]) WITH ORDINALITY AS demo(age, sex, position)
			CROSS JOIN LATERAL (SELECT 'resident-kawagoe-' || lpad(($2::integer + position - 1)::text, 6, '0') AS id) AS resident
			ON CONFLICT (id) DO UPDATE SET postal_code = EXCLUDED.postal_code,
				wallet = EXCLUDED.wallet, age = EXCLUDED.age, sex = EXCLUDED.sex
			WHERE (residents.postal_code, residents.wallet, residents.age, residents.sex)
				IS DISTINCT FROM (EXCLUDED.postal_code, EXCLUDED.wallet, EXCLUDED.age, EXCLUDED.sex)`,
			area.PostalCode, area.First, pq.Array(ages), pq.Array(sexes)); err != nil {
			return fmt.Errorf("save Kawagoe residents for postal code %s: %w", area.PostalCode, err)
		}
	}
	return tx.Commit()
}
