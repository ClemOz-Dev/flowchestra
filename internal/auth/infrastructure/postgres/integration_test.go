//go:build integration

package postgres_test

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
)

func setupPool(t *testing.T) *pgxpool.Pool {
	t.Helper()

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	t.Cleanup(cancel)

	connStr, cleanup, err := resolveConnectionString(ctx)
	if err != nil {
		t.Skipf("integration database unavailable: %v", err)
	}
	if cleanup != nil {
		t.Cleanup(cleanup)
	}

	pool, err := pgxpool.New(ctx, connStr)
	if err != nil {
		t.Fatalf("connect pool: %v", err)
	}
	t.Cleanup(pool.Close)

	applyMigrations(t, pool)
	truncateTables(t, pool)

	return pool
}

func resolveConnectionString(ctx context.Context) (string, func(), error) {
	if connStr := os.Getenv("DATABASE_URL"); connStr != "" {
		return connStr, nil, nil
	}

	if !dockerAvailable() {
		return "", nil, errors.New("set DATABASE_URL or install Docker for testcontainers")
	}

	container, err := postgres.Run(ctx,
		"postgres:16-alpine",
		postgres.WithDatabase("flowchestra"),
		postgres.WithUsername("flowchestra"),
		postgres.WithPassword("flowchestra"),
		postgres.BasicWaitStrategies(),
	)
	if err != nil {
		return "", nil, errors.New("set DATABASE_URL or install Docker for testcontainers")
	}

	connStr, err := container.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		_ = container.Terminate(context.Background())
		return "", nil, err
	}

	cleanup := func() {
		_ = container.Terminate(context.Background())
	}
	return connStr, cleanup, nil
}

func dockerAvailable() bool {
	if _, err := exec.LookPath("docker"); err != nil {
		return false
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return exec.CommandContext(ctx, "docker", "info").Run() == nil
}

func applyMigrations(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()

	sql, err := os.ReadFile(migrationsPath())
	if err != nil {
		t.Fatalf("read migrations: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if _, err := pool.Exec(ctx, string(sql)); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}
}

func truncateTables(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	_, err := pool.Exec(ctx, "TRUNCATE TABLE users, audit_events RESTART IDENTITY")
	if err != nil {
		t.Fatalf("truncate tables: %v", err)
	}
}

func migrationsPath() string {
	_, filename, _, _ := runtime.Caller(0)
	dir := filepath.Dir(filename)
	for {
		candidate := filepath.Join(dir, "migrations", "001_init.sql")
		if _, err := os.Stat(candidate); err == nil {
			return candidate
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return filepath.Join(filepath.Dir(filename), "..", "..", "..", "..", "migrations", "001_init.sql")
}
