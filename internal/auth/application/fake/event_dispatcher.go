package fake

import (
	"context"
	"sync"
)

type EventDispatcher struct {
	mu     sync.Mutex
	Events []any
}

func NewEventDispatcher() *EventDispatcher {
	return &EventDispatcher{}
}

func (d *EventDispatcher) Dispatch(_ context.Context, events ...any) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.Events = append(d.Events, events...)
	return nil
}

func (d *EventDispatcher) Count() int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return len(d.Events)
}
