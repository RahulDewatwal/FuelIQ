// seed.go seeds reference data required for the application to function.
// Run with: go run scripts/seed/seed.go
// Or via:   make seed
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/jackc/pgx/v5"
)

func main() {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://fueliq:fueliq_secret@localhost:5432/fueliq?sslmode=disable"
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	conn, err := pgx.Connect(ctx, dbURL)
	if err != nil {
		log.Fatalf("seed: connect to postgres: %v", err)
	}
	defer func() { _ = conn.Close(ctx) }()

	log.Println("Connected to database. Seeding reference data...")

	if err := seedOperators(ctx, conn); err != nil {
		log.Fatalf("seed operators: %v", err)
	}

	log.Println("Seed completed successfully.")
}

type operator struct {
	id          string
	name        string
	countryCode string
}

func seedOperators(ctx context.Context, conn *pgx.Conn) error {
	// Ensure station_operators table exists (created in Milestone 1 migration).
	// This seed is idempotent: ON CONFLICT DO NOTHING.
	exists, err := tableExists(ctx, conn, "station_operators")
	if err != nil {
		return err
	}
	if !exists {
		log.Println("station_operators table does not exist yet — skipping operator seed. Run migrations first.")
		return nil
	}

	operators := []operator{
		{"20000000-0000-0000-0000-000000000001", "Indraprastha Gas Limited (IGL)", "IND"},
		{"20000000-0000-0000-0000-000000000002", "Adani Total Gas", "IND"},
		{"20000000-0000-0000-0000-000000000003", "Mahanagar Gas Limited (MGL)", "IND"},
		{"20000000-0000-0000-0000-000000000004", "Indian Oil Corporation (IOCL)", "IND"},
		{"20000000-0000-0000-0000-000000000005", "Hindustan Petroleum (HPCL)", "IND"},
		{"20000000-0000-0000-0000-000000000006", "Bharat Petroleum (BPCL)", "IND"},
		{"20000000-0000-0000-0000-000000000007", "Gujarat Gas", "IND"},
		{"20000000-0000-0000-0000-000000000008", "Torrent Gas", "IND"},
	}

	for _, op := range operators {
		_, err := conn.Exec(ctx,
			`INSERT INTO station_operators (id, name, country_code)
			 VALUES ($1, $2, $3)
			 ON CONFLICT (id) DO NOTHING`,
			op.id, op.name, op.countryCode,
		)
		if err != nil {
			return fmt.Errorf("insert operator %q: %w", op.name, err)
		}
		log.Printf("  ✓ operator: %s", op.name)
	}

	return nil
}

func tableExists(ctx context.Context, conn *pgx.Conn, tableName string) (bool, error) {
	var exists bool
	err := conn.QueryRow(ctx,
		`SELECT EXISTS (
			SELECT FROM information_schema.tables
			WHERE table_schema = 'public'
			AND table_name = $1
		)`, tableName,
	).Scan(&exists)
	return exists, err
}
