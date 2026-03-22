package trace

import (
	"context"
	"net/http"
	"testing"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestTransport_InjectsHeader(t *testing.T) {
	var gotHeader string
	base := roundTripFunc(func(req *http.Request) (*http.Response, error) {
		gotHeader = req.Header.Get(Header)
		return &http.Response{StatusCode: 200}, nil
	})

	tr := Transport(base)
	ctx := With(context.Background(), "test-trace-id")
	req, _ := http.NewRequestWithContext(ctx, "GET", "http://example.com", nil)
	_, _ = tr.RoundTrip(req)

	if gotHeader != "test-trace-id" {
		t.Fatalf("got %q, want %q", gotHeader, "test-trace-id")
	}
}

func TestTransport_NoID_NoHeader(t *testing.T) {
	var gotHeader string
	base := roundTripFunc(func(req *http.Request) (*http.Response, error) {
		gotHeader = req.Header.Get(Header)
		return &http.Response{StatusCode: 200}, nil
	})

	tr := Transport(base)
	req, _ := http.NewRequestWithContext(context.Background(), "GET", "http://example.com", nil)
	_, _ = tr.RoundTrip(req)

	if gotHeader != "" {
		t.Fatalf("expected no header, got %q", gotHeader)
	}
}

func TestTransport_DoesNotMutateOriginalRequest(t *testing.T) {
	base := roundTripFunc(func(req *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: 200}, nil
	})

	tr := Transport(base)
	ctx := With(context.Background(), "test-trace-id")
	req, _ := http.NewRequestWithContext(ctx, "GET", "http://example.com", nil)
	_, _ = tr.RoundTrip(req)

	if req.Header.Get(Header) != "" {
		t.Fatal("original request should not be mutated")
	}
}

func TestTransport_NilBase_UsesDefault(t *testing.T) {
	tr := Transport(nil)
	if tr == nil {
		t.Fatal("expected non-nil transport")
	}
}
