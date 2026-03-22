package trace

import (
	"context"
	"testing"
)

func TestInjectHeaders_AddsTraceID(t *testing.T) {
	ctx := With(context.Background(), "q-trace")
	headers := map[string]string{"existing": "value"}
	headers = InjectHeaders(ctx, headers)

	if headers[QueueHeader] != "q-trace" {
		t.Fatalf("got %q, want %q", headers[QueueHeader], "q-trace")
	}
	if headers["existing"] != "value" {
		t.Fatal("existing header was lost")
	}
}

func TestInjectHeaders_NilMap(t *testing.T) {
	ctx := With(context.Background(), "q-trace")
	headers := InjectHeaders(ctx, nil)

	if headers == nil {
		t.Fatal("expected non-nil map")
	}
	if headers[QueueHeader] != "q-trace" {
		t.Fatalf("got %q, want %q", headers[QueueHeader], "q-trace")
	}
}

func TestInjectHeaders_NoTraceID_ReturnsOriginal(t *testing.T) {
	headers := map[string]string{"existing": "value"}
	got := InjectHeaders(context.Background(), headers)

	if _, ok := got[QueueHeader]; ok {
		t.Fatal("should not inject empty trace ID")
	}
}

func TestExtractContext_SetsTraceID(t *testing.T) {
	headers := map[string]string{QueueHeader: "extracted-trace"}
	ctx := ExtractContext(context.Background(), headers)

	if got := Get(ctx); got != "extracted-trace" {
		t.Fatalf("got %q, want %q", got, "extracted-trace")
	}
}

func TestExtractContext_MissingHeader_NoOp(t *testing.T) {
	ctx := ExtractContext(context.Background(), map[string]string{})
	if got := Get(ctx); got != "" {
		t.Fatalf("expected empty, got %q", got)
	}
}

func TestExtractContext_NilHeaders_NoOp(t *testing.T) {
	ctx := ExtractContext(context.Background(), nil)
	if got := Get(ctx); got != "" {
		t.Fatalf("expected empty, got %q", got)
	}
}
