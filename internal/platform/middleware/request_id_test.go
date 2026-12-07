package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/platform/httpx"
)

func TestRequestID_GeneratesWhenMissing(t *testing.T) {
	var gotID string
	h := RequestID(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotID = httpx.RequestID(r.Context())
	}))

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if gotID == "" {
		t.Fatal("expected request ID in context")
	}
	if rec.Header().Get(requestIDHeader) != gotID {
		t.Fatalf("response header: got %q want %q", rec.Header().Get(requestIDHeader), gotID)
	}
}

func TestRequestID_PreservesIncomingHeader(t *testing.T) {
	const incoming = "client-request-id-42"
	var gotID string
	h := RequestID(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotID = httpx.RequestID(r.Context())
	}))

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set(requestIDHeader, incoming)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if gotID != incoming {
		t.Fatalf("context ID: got %q want %q", gotID, incoming)
	}
	if rec.Header().Get(requestIDHeader) != incoming {
		t.Fatalf("response header: got %q want %q", rec.Header().Get(requestIDHeader), incoming)
	}
}
