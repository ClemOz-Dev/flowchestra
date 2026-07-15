package events

import (
	"context"
	"log/slog"

	"flowchestra/internal/auth/application"
)

// SyncDispatcher invokes registered handlers synchronously.
// Replace or extend when external messaging is needed.
type SyncDispatcher struct {
	logger *slog.Logger
}

func NewSyncDispatcher(logger *slog.Logger) *SyncDispatcher {
	return &SyncDispatcher{logger: logger}
}

func (d *SyncDispatcher) Dispatch(ctx context.Context, events ...any) error {
	for _, event := range events {
		d.logger.InfoContext(ctx, "domain event dispatched", slog.Any("event", event))
	}
	return nil
}

var _ application.EventDispatcher = (*SyncDispatcher)(nil)
