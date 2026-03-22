package trace

import (
	"context"
	"testing"
)

func TestNew_GeneratesID(t *testing.T) {
	ctx := New(context.Background())
	id := Get(ctx)
	if id == "" {
		t.Fatal("expected non-empty trace ID")
	}
	if len(id) != idBytes*2 {
		t.Fatalf("expected %d hex chars, got %d", idBytes*2, len(id))
	}
}

func TestNew_UniqueIDs(t *testing.T) {
	ctx1 := New(context.Background())
	ctx2 := New(context.Background())
	if Get(ctx1) == Get(ctx2) {
		t.Fatal("expected unique trace IDs")
	}
}

func TestWith_StoresID(t *testing.T) {
	ctx := With(context.Background(), "abc123")
	if got := Get(ctx); got != "abc123" {
		t.Fatalf("got %q, want %q", got, "abc123")
	}
}

func TestWith_EmptyID_NoOp(t *testing.T) {
	ctx := With(context.Background(), "")
	if got := Get(ctx); got != "" {
		t.Fatalf("expected empty, got %q", got)
	}
}

func TestGet_MissingKey_ReturnsEmpty(t *testing.T) {
	if got := Get(context.Background()); got != "" {
		t.Fatalf("expected empty, got %q", got)
	}
}
