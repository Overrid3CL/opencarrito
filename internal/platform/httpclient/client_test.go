package httpclient

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestDoJSON_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "ApiKey 123" {
			t.Errorf("missing/incorrect auth header: %q", got)
		}
		if got := r.Header.Get("Content-Type"); got != "application/json" {
			t.Errorf("expected application/json, got %q", got)
		}
		body, _ := io.ReadAll(r.Body)
		if string(body) != `{"foo":"bar"}` {
			t.Errorf("unexpected body: %s", body)
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"ok":true}`)
	}))
	defer srv.Close()

	c := New(Options{
		BaseURL: srv.URL,
		DefaultHeaders: http.Header{
			"Authorization": []string{"ApiKey 123"},
		},
	})
	var resp struct {
		OK bool `json:"ok"`
	}
	if err := c.DoJSON(context.Background(), "POST", "/echo", map[string]string{"foo": "bar"}, &resp); err != nil {
		t.Fatalf("DoJSON: %v", err)
	}
	if !resp.OK {
		t.Fatalf("expected ok=true")
	}
}

func TestDoJSON_NonOKReturnsError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprint(w, `{"error":"nope"}`)
	}))
	defer srv.Close()

	c := New(Options{BaseURL: srv.URL, MaxRetries: 1})
	err := c.DoJSON(context.Background(), "POST", "/x", map[string]string{"a": "b"}, nil)
	var hErr *Error
	if !errors.As(err, &hErr) {
		t.Fatalf("expected *Error, got %v", err)
	}
	if hErr.Status != http.StatusBadRequest {
		t.Fatalf("status mismatch: %d", hErr.Status)
	}
	if !strings.Contains(string(hErr.Body), "nope") {
		t.Fatalf("body not preserved: %s", hErr.Body)
	}
}

func TestDoRetriesOn5xx(t *testing.T) {
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := calls.Add(1)
		if n < 3 {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `{"ok":true}`)
	}))
	defer srv.Close()

	c := New(Options{BaseURL: srv.URL, MaxRetries: 3, BaseBackoff: 1 * time.Millisecond, MaxBackoff: 5 * time.Millisecond})
	var resp struct {
		OK bool `json:"ok"`
	}
	if err := c.DoJSON(context.Background(), "GET", "/r", nil, &resp); err != nil {
		t.Fatalf("expected eventual success, got %v", err)
	}
	if calls.Load() != 3 {
		t.Fatalf("expected 3 calls, got %d", calls.Load())
	}
}

func TestDoStopsAfterMaxRetries(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
	}))
	defer srv.Close()
	c := New(Options{BaseURL: srv.URL, MaxRetries: 2, BaseBackoff: 1 * time.Millisecond, MaxBackoff: 2 * time.Millisecond})
	err := c.DoJSON(context.Background(), "GET", "/", nil, nil)
	if !errors.Is(err, ErrMaxRetries) {
		t.Fatalf("expected ErrMaxRetries, got %v", err)
	}
}

func TestDo429RespectsRetryAfter(t *testing.T) {
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := calls.Add(1)
		if n == 1 {
			w.Header().Set("Retry-After", "0")
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()
	c := New(Options{BaseURL: srv.URL, MaxRetries: 2, BaseBackoff: 1 * time.Millisecond, MaxBackoff: 2 * time.Millisecond})
	resp, err := c.Do(context.Background(), Request{Method: "GET", Path: "/"})
	if err != nil {
		t.Fatalf("expected success, got %v", err)
	}
	resp.Body.Close()
	if calls.Load() != 2 {
		t.Fatalf("expected 2 calls, got %d", calls.Load())
	}
}

func TestDoMultipart(t *testing.T) {
	var capturedFields []string
	var capturedFiles []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mediaType, params, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
		if err != nil {
			t.Errorf("media type: %v", err)
			return
		}
		if mediaType != "multipart/form-data" {
			t.Errorf("expected multipart/form-data, got %s", mediaType)
		}
		mr := multipart.NewReader(r.Body, params["boundary"])
		for {
			part, err := mr.NextPart()
			if errors.Is(err, io.EOF) {
				break
			}
			if err != nil {
				t.Errorf("read part: %v", err)
				return
			}
			data, _ := io.ReadAll(part)
			if part.FileName() != "" {
				capturedFiles = append(capturedFiles, part.FormName()+":"+part.FileName()+":"+string(data))
			} else {
				capturedFields = append(capturedFields, part.FormName()+"="+string(data))
			}
			part.Close()
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"ok":true}`)
	}))
	defer srv.Close()

	c := New(Options{BaseURL: srv.URL, MaxRetries: 1})
	mr := &MultipartRequest{}
	mr.AddField("input", `{"hello":"chile"}`)
	mr.AddFile("files", "cert.pfx", "application/x-pkcs12", []byte("PFXDATA"))
	mr.AddFile("files2", "caf.xml", "application/xml", []byte("<CAF/>"))
	body, hErr, err := c.DoMultipart(context.Background(), "/upload", mr)
	if err != nil {
		t.Fatalf("DoMultipart: %v", err)
	}
	if hErr != nil {
		t.Fatalf("unexpected upstream error: %v", hErr)
	}
	var resp struct {
		OK bool `json:"ok"`
	}
	if err := json.Unmarshal(body, &resp); err != nil || !resp.OK {
		t.Fatalf("unexpected body: %s err=%v", body, err)
	}
	if len(capturedFields) != 1 || capturedFields[0] != `input={"hello":"chile"}` {
		t.Fatalf("captured fields: %v", capturedFields)
	}
	if len(capturedFiles) != 2 {
		t.Fatalf("expected 2 files, got %v", capturedFiles)
	}
}

func TestDoMultipart_NonOK(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		fmt.Fprint(w, `bad apikey`)
	}))
	defer srv.Close()
	c := New(Options{BaseURL: srv.URL, MaxRetries: 1})
	mr := &MultipartRequest{}
	mr.AddField("k", "v")
	body, hErr, err := c.DoMultipart(context.Background(), "/x", mr)
	if err != nil {
		t.Fatalf("DoMultipart: %v", err)
	}
	if hErr == nil || hErr.Status != http.StatusUnauthorized {
		t.Fatalf("expected 401 hErr, got %v", hErr)
	}
	if !strings.Contains(string(body), "bad apikey") {
		t.Fatalf("body not preserved: %s", body)
	}
}

func TestRateLimiterIsCalled(t *testing.T) {
	var waits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	limiter := fakeLimiter{wait: func(ctx context.Context) error {
		waits.Add(1)
		return nil
	}}
	c := New(Options{BaseURL: srv.URL, MaxRetries: 1, RateLimiter: limiter})
	resp, err := c.Do(context.Background(), Request{Method: "GET", Path: "/"})
	if err != nil {
		t.Fatalf("do: %v", err)
	}
	resp.Body.Close()
	if waits.Load() == 0 {
		t.Fatalf("limiter not consulted")
	}
}

type fakeLimiter struct{ wait func(context.Context) error }

func (f fakeLimiter) Wait(ctx context.Context) error { return f.wait(ctx) }

func TestTokenBucket(t *testing.T) {
	bucket := NewTokenBucket(50, 1) // 50 tokens/s, burst 1
	if bucket == nil {
		t.Fatal("bucket should be non-nil")
	}
	ctx := context.Background()
	start := time.Now()
	for i := 0; i < 4; i++ {
		if err := bucket.Wait(ctx); err != nil {
			t.Fatalf("wait %d: %v", i, err)
		}
	}
	elapsed := time.Since(start)
	if elapsed < 30*time.Millisecond {
		t.Fatalf("token bucket too fast (%v); should rate-limit", elapsed)
	}
}

func TestCompositeLimiter(t *testing.T) {
	calls1, calls2 := 0, 0
	c := NewCompositeLimiter(
		fakeLimiter{wait: func(ctx context.Context) error { calls1++; return nil }},
		nil,
		fakeLimiter{wait: func(ctx context.Context) error { calls2++; return nil }},
	)
	if err := c.Wait(context.Background()); err != nil {
		t.Fatal(err)
	}
	if calls1 != 1 || calls2 != 1 {
		t.Fatalf("expected both limiters consulted, got %d %d", calls1, calls2)
	}
}

func TestApplyHeadersMerges(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "override" {
			t.Errorf("expected override header, got %q", got)
		}
		if got := r.Header.Get("X-Default"); got != "yes" {
			t.Errorf("missing default header, got %q", got)
		}
		if got := r.Header.Get("User-Agent"); got != "opencarrito-tests" {
			t.Errorf("user-agent missing, got %q", got)
		}
	}))
	defer srv.Close()
	c := New(Options{
		BaseURL:        srv.URL,
		MaxRetries:     1,
		UserAgent:      "opencarrito-tests",
		DefaultHeaders: http.Header{"Authorization": []string{"default"}, "X-Default": []string{"yes"}},
	})
	resp, err := c.Do(context.Background(), Request{Method: "GET", Path: "/", Header: http.Header{"Authorization": []string{"override"}}})
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
}
