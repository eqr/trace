package trace

import (
	"context"
	"log/slog"
)

type slogHandler struct {
	base slog.Handler
}

// SlogHandler wraps a slog.Handler to automatically add a trace_id attribute
// from the context to every log record.
func SlogHandler(base slog.Handler) slog.Handler {
	return &slogHandler{base: base}
}

func (h *slogHandler) Enabled(ctx context.Context, level slog.Level) bool {
	return h.base.Enabled(ctx, level)
}

func (h *slogHandler) Handle(ctx context.Context, r slog.Record) error {
	if id := Get(ctx); id != "" {
		r.AddAttrs(slog.String("trace_id", id))
	}
	return h.base.Handle(ctx, r)
}

func (h *slogHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return &slogHandler{base: h.base.WithAttrs(attrs)}
}

func (h *slogHandler) WithGroup(name string) slog.Handler {
	return &slogHandler{base: h.base.WithGroup(name)}
}
