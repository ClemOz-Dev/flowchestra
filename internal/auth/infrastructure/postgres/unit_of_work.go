package postgres

import (
	"flowchestra/internal/auth/application"
	platformpostgres "flowchestra/internal/platform/postgres"
)

// UnitOfWork re-exports the shared postgres transaction coordinator.
type UnitOfWork = platformpostgres.UnitOfWork

var _ application.UnitOfWork = (*UnitOfWork)(nil)
