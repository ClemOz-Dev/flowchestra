package logging

import (
	"context"
	"log/slog"
)

// Logger is the technical logging port. Audit and business errors use separate channels.
type Logger interface {
	Debug(ctx context.Context, msg string, attrs ...slog.Attr)
	Info(ctx context.Context, msg string, attrs ...slog.Attr)
	Warn(ctx context.Context, msg string, attrs ...slog.Attr)
	Error(ctx context.Context, msg string, attrs ...slog.Attr)
}

// Slog adapts slog to the Logger port.
type Slog struct {
	base *slog.Logger
}

func NewSlog(base *slog.Logger) *Slog {
	return &Slog{base: base}
}

func (l *Slog) Debug(ctx context.Context, msg string, attrs ...slog.Attr) {
	l.base.LogAttrs(ctx, slog.LevelDebug, msg, attrs...)
}

func (l *Slog) Info(ctx context.Context, msg string, attrs ...slog.Attr) {
	l.base.LogAttrs(ctx, slog.LevelInfo, msg, attrs...)
}

func (l *Slog) Warn(ctx context.Context, msg string, attrs ...slog.Attr) {
	l.base.LogAttrs(ctx, slog.LevelWarn, msg, attrs...)
}

func (l *Slog) Error(ctx context.Context, msg string, attrs ...slog.Attr) {
	l.base.LogAttrs(ctx, slog.LevelError, msg, attrs...)
}
