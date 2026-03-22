package trace

import (
	"context"
	"crypto/rand"
	"encoding/hex"
)

const (
	Header      = "X-Trace-ID"
	QueueHeader = "trace_id"
	idBytes     = 8
)

type contextKey struct{}

// New generates a random trace ID and stores it in the context.
func New(ctx context.Context) context.Context {
	return With(ctx, generateID())
}

// With stores an existing trace ID in the context.
func With(ctx context.Context, id string) context.Context {
	if id == "" {
		return ctx
	}
	return context.WithValue(ctx, contextKey{}, id)
}

// Get retrieves the trace ID from the context, or "" if absent.
func Get(ctx context.Context) string {
	v, _ := ctx.Value(contextKey{}).(string)
	return v
}

func generateID() string {
	b := make([]byte, idBytes)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
