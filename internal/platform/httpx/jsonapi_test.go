package httpx

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type envelope struct {
	Error APIErrorBody `json:"error"`
}

func decode(t *testing.T, rec *httptest.ResponseRecorder) envelope {
	t.Helper()
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Fatalf("Content-Type = %q", ct)
	}
	var e envelope
	if err := json.Unmarshal(rec.Body.Bytes(), &e); err != nil {
		t.Fatalf("body is not the error envelope: %v (%s)", err, rec.Body.String())
	}
	return e
}

func TestAPIErrors_EnvelopeAndRequestID(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req = req.WithContext(WithRequestID(req.Context(), "req-123"))

	cases := []struct {
		name   string
		write  func(w http.ResponseWriter)
		status int
		code   string
	}{
		{"generic", func(w http.ResponseWriter) { WriteAPIError(w, req, 418, "teapot", "soy una tetera") }, 418, "teapot"},
		{"not found", func(w http.ResponseWriter) { WriteAPINotFound(w, req) }, 404, "not_found"},
		{"forbidden default code", func(w http.ResponseWriter) { WriteAPIForbidden(w, req, "", "") }, 403, "forbidden"},
		{"forbidden custom code", func(w http.ResponseWriter) { WriteAPIForbidden(w, req, "insufficient_scope", "x") }, 403, "insufficient_scope"},
		{"bad request", func(w http.ResponseWriter) { WriteAPIBadRequest(w, req, "json roto") }, 400, "bad_request"},
		{"internal", func(w http.ResponseWriter) { WriteAPIInternalError(w, req) }, 500, "internal_error"},
		{"validation", func(w http.ResponseWriter) { WriteAPIValidationError(w, req, map[string]string{"name": "obligatorio"}) }, 422, "validation_failed"},
	}
	for _, tc := range cases {
		rec := httptest.NewRecorder()
		tc.write(rec)
		if rec.Code != tc.status {
			t.Errorf("%s: status %d want %d", tc.name, rec.Code, tc.status)
		}
		e := decode(t, rec)
		if e.Error.Code != tc.code || e.Error.RequestID != "req-123" {
			t.Errorf("%s: %+v", tc.name, e.Error)
		}
	}

	rec := httptest.NewRecorder()
	WriteAPIValidationError(rec, req, map[string]string{"name": "obligatorio"})
	if f := decode(t, rec).Error.Fields; f["name"] != "obligatorio" {
		t.Errorf("fields = %v", f)
	}
}

func TestWriteAPIError_NilRequest(t *testing.T) {
	rec := httptest.NewRecorder()
	WriteAPIError(rec, nil, 400, "bad_request", "m")
	if e := decode(t, rec); e.Error.Code != "bad_request" || e.Error.RequestID != "" {
		t.Fatalf("%+v", e.Error)
	}
}

func TestFormMiddleware_LeavesAPIBodyUntouched(t *testing.T) {
	var got string
	h := FormMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b := make([]byte, 64)
		n, _ := r.Body.Read(b)
		got = string(b[:n])
	}))
	req := httptest.NewRequest(http.MethodPost, "/api/v1/clients", strings.NewReader(`{"name":"x"}`))
	req.Header.Set("Content-Type", "application/json")
	h.ServeHTTP(httptest.NewRecorder(), req)
	if got != `{"name":"x"}` {
		t.Fatalf("FormMiddleware consumed the API body: %q", got)
	}
}
