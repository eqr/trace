package trace

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestMiddleware_GeneratesID_WhenMissing(t *testing.T) {
	var gotID string
	handler := Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotID = Get(r.Context())
	}))

	req := httptest.NewRequest("GET", "/", nil)
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	if gotID == "" {
		t.Fatal("expected generated trace ID in context")
	}
	if rr.Header().Get(Header) != gotID {
		t.Fatalf("response header = %q, want %q", rr.Header().Get(Header), gotID)
	}
}

func TestMiddleware_PreservesExistingID(t *testing.T) {
	var gotID string
	handler := Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotID = Get(r.Context())
	}))

	req := httptest.NewRequest("GET", "/", nil)
	req.Header.Set(Header, "existing-id")
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	if gotID != "existing-id" {
		t.Fatalf("got %q, want %q", gotID, "existing-id")
	}
	if rr.Header().Get(Header) != "existing-id" {
		t.Fatalf("response header = %q, want %q", rr.Header().Get(Header), "existing-id")
	}
}
