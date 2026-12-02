// Package postgres opens the poll and runs the migrations.
package postgres

import (
	"context"
	"errors"
	"strings"

	"github.com/Van-sh/murmur/db"
	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/pgx/v5"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	UNIQUE_VIOLATION_ERROR   = "23505"
	DUPLICATE_DATABASE_ERROR = "42P04"
)

// Connect opens a pool and checks that the dataase answers.
func Connect(ctx context.Context, url string) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, err
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}

	return pool, nil
}

// Migrate applies the migrations that haven't run yet.
func Migrate(url string) error {
	src, err := iofs.New(db.Migrations, "migrations")
	if err != nil {
		return err
	}

	target := strings.Replace(url, "postgres://", "pgx5://", 1)
	m, err := migrate.NewWithSourceInstance("iofs", src, target)
	if err != nil {
		return err
	}
	defer m.Close()

	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return err
	}

	return nil
}
