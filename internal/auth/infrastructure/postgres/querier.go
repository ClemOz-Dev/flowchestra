package postgres

import (
	"context"

	platformpostgres "flowchestra/internal/platform/postgres"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type querier interface {
	Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

func (r *UserRepository) querier(ctx context.Context) querier {
	if tx, ok := platformpostgres.TxFromContext(ctx); ok {
		return tx
	}
	return r.pool
}
