// Package testutil gives tests an isolated PostgreSQL schema per test (migrated with goose)
// plus raw-SQL fixtures, so concept packages can be tested without importing each other.
// Set TEST_DATABASE_URL (see .env.example); without it DB tests are skipped.
package testutil

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"sewagear/internal/db"
)

var counter atomic.Int64

// Pool returns a pool bound to a fresh, fully migrated schema that is dropped after the test.
func Pool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set; skipping database test")
	}
	ctx := context.Background()
	admin, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	schema := fmt.Sprintf("t_%d_%d_%d", os.Getpid(), time.Now().UnixNano(), counter.Add(1))
	if _, err := admin.Exec(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		t.Fatal(err)
	}
	cfg.ConnConfig.RuntimeParams["search_path"] = schema
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		pool.Close()
		_, _ = admin.Exec(ctx, "DROP SCHEMA "+schema+" CASCADE")
		admin.Close()
	})
	if err := db.Migrate(pool); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return pool
}

// WantErr fails unless err matches want (nil = no error expected).
func WantErr(t *testing.T, err, want error) {
	t.Helper()
	switch {
	case want == nil && err != nil:
		t.Fatalf("unexpected error: %v", err)
	case want != nil && !errors.Is(err, want):
		t.Fatalf("got error %v, want kind %v", err, want)
	}
}

func insert(t *testing.T, pool *pgxpool.Pool, sql string, args ...any) int64 {
	t.Helper()
	var id int64
	if err := pool.QueryRow(context.Background(), sql, args...).Scan(&id); err != nil {
		t.Fatalf("fixture: %v", err)
	}
	return id
}

func User(t *testing.T, pool *pgxpool.Pool) int64 {
	n := counter.Add(1)
	return insert(t, pool, `INSERT INTO users (email,name,password_hash) VALUES ($1,'Fixture','x') RETURNING id`, fmt.Sprintf("f%d@test.id", n))
}

func Category(t *testing.T, pool *pgxpool.Pool) int64 {
	return insert(t, pool, `INSERT INTO categories (name) VALUES ($1) RETURNING id`, fmt.Sprintf("cat-%d", counter.Add(1)))
}

func Gear(t *testing.T, pool *pgxpool.Pool, stock int64) int64 {
	cat := Category(t, pool)
	return insert(t, pool, `INSERT INTO gears (category_id,name,daily_price,stock) VALUES ($1,$2,10000,$3) RETURNING id`, cat, fmt.Sprintf("gear-%d", counter.Add(1)), stock)
}

func Rental(t *testing.T, pool *pgxpool.Pool, customerID int64, status string) int64 {
	return insert(t, pool, `INSERT INTO rentals (customer_id,start_date,end_date,status,total_price) VALUES ($1,'2030-01-01','2030-01-03',$2,30000) RETURNING id`, customerID, status)
}
