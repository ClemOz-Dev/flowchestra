package fake

import (
	"context"
	"sync"

	"flowchestra/internal/platform/audit"
)

type AuditRecorder struct {
	mu     sync.Mutex
	Events []audit.Event
}

func NewAuditRecorder() *AuditRecorder {
	return &AuditRecorder{}
}

func (r *AuditRecorder) Record(_ context.Context, event audit.Event) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.Events = append(r.Events, event)
	return nil
}

func (r *AuditRecorder) Last() (audit.Event, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.Events) == 0 {
		return audit.Event{}, false
	}
	return r.Events[len(r.Events)-1], true
}
