package testdb

import (
	"context"
	"errors"
	"testing"

	"github.com/Van-sh/murmur/internal/platform/postgres"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// The Compose Postgres (mise run up). Tests get a database of their own, never the one the API uses.
const (
	adminURL = "postgres://murmur:murmur@localhost:5433/murmur?sslmode=disable&connect_timeout=5"
	testURL  = "postgres://murmur:murmur@localhost:5433/murmur_test?sslmode=disable&connect_timeout=5"
)

// New returns a pool on murmur_test, migrated, with every table empty.
func New(t *testing.T) *pgxpool.Pool {
	t.Helper()
	ctx := context.Background()

	admin, err := pgx.Connect(ctx, adminURL)
	if err != nil {
		t.Fatalf("connect to postgres (did you run \"mise run up\"?): %v", err)
	}
	defer admin.Close(ctx)
	_, err = admin.Exec(ctx,
		`create database murmur_test`)
	var pgErr *pgconn.PgError
	if err != nil && !(errors.As(err, &pgErr) && pgErr.Code == postgres.DUPLICATE_DATABASE_ERROR) {
		t.Fatalf("create murmur_test: %v", err)
	}

	if err := postgres.Migrate(testURL); err != nil {
		t.Fatalf("migrate murmur_test: %v", err)
	}

	pool, err := postgres.Connect(ctx, testURL)
	if err != nil {
		t.Fatalf("connect to murmur_test: %v", err)
	}
	t.Cleanup(pool.Close)

	if _, err := pool.Exec(ctx,
		`truncate users, posts, follows restart identity`); err != nil {
		t.Fatalf("empty the tables: %v", err)
	}

	return pool
}
