package audit

import "time"

// Outcome describes whether an audited action succeeded or failed.
type Outcome string

const (
	OutcomeSuccess Outcome = "success"
	OutcomeFailure Outcome = "failure"
)

// Event is an append-only business audit record.
// This is not event sourcing — it is an explicit audit trail.
type Event struct {
	Type          string
	ActorID       string
	EntityType    string
	EntityID      string
	Outcome       Outcome
	ReasonCode    string
	CorrelationID string
	Metadata      map[string]string
	Timestamp     time.Time
}
