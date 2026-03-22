package trace

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"testing"
)

func TestSlogHandler_AddsTraceID(t *testing.T) {
	var buf bytes.Buffer
	base := slog.NewJSONHandler(&buf, nil)
	h := SlogHandler(base)
	logger := slog.New(h)

	ctx := With(context.Background(), "slog-trace-id")
	logger.InfoContext(ctx, "test message")

	var entry map[string]any
	if err := json.Unmarshal(buf.Bytes(), &entry); err != nil {
		t.Fatalf("parse log: %v", err)
	}
	if got := entry["trace_id"]; got != "slog-trace-id" {
		t.Fatalf("trace_id = %v, want %q", got, "slog-trace-id")
	}
}

func TestSlogHandler_NoTraceID_NoAttribute(t *testing.T) {
	var buf bytes.Buffer
	base := slog.NewJSONHandler(&buf, nil)
	h := SlogHandler(base)
	logger := slog.New(h)

	logger.InfoContext(context.Background(), "test message")

	var entry map[string]any
	if err := json.Unmarshal(buf.Bytes(), &entry); err != nil {
		t.Fatalf("parse log: %v", err)
	}
	if _, ok := entry["trace_id"]; ok {
		t.Fatal("expected no trace_id attribute")
	}
}

func TestSlogHandler_WithAttrs_PreservesWrapping(t *testing.T) {
	var buf bytes.Buffer
	base := slog.NewJSONHandler(&buf, nil)
	h := SlogHandler(base)
	logger := slog.New(h).With("service", "test")

	ctx := With(context.Background(), "attr-trace")
	logger.InfoContext(ctx, "test")

	var entry map[string]any
	if err := json.Unmarshal(buf.Bytes(), &entry); err != nil {
		t.Fatalf("parse log: %v", err)
	}
	if got := entry["trace_id"]; got != "attr-trace" {
		t.Fatalf("trace_id = %v, want %q", got, "attr-trace")
	}
	if got := entry["service"]; got != "test" {
		t.Fatalf("service = %v, want %q", got, "test")
	}
}
