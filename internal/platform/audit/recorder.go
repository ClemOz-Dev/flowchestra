package audit

import "context"

// Recorder persists append-only audit events.
// Application use cases depend on this port; infrastructure provides the implementation.
type Recorder interface {
	Record(ctx context.Context, event Event) error
}
