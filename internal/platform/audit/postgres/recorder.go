package postgres

import (
	"context"
	"encoding/json"

	"flowchestra/internal/platform/audit"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Recorder struct {
	pool *pgxpool.Pool
}

func NewRecorder(pool *pgxpool.Pool) *Recorder {
	return &Recorder{pool: pool}
}

func (r *Recorder) Record(ctx context.Context, event audit.Event) error {
	metadata, err := json.Marshal(event.Metadata)
	if err != nil {
		return err
	}

	const query = `
		INSERT INTO audit_events (
			event_type, actor_id, entity_type, entity_id,
			outcome, reason_code, correlation_id, metadata, created_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`
	_, err = r.pool.Exec(ctx, query,
		event.Type,
		event.ActorID,
		event.EntityType,
		event.EntityID,
		string(event.Outcome),
		event.ReasonCode,
		event.CorrelationID,
		metadata,
		event.Timestamp,
	)
	return err
}

var _ audit.Recorder = (*Recorder)(nil)
