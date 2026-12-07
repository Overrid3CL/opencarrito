package assistant

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

const okBody = `{"content":[{"type":"thinking","thinking":""},{"type":"text","text":"Hola "},{"type":"text","text":"mundo"}],
"stop_reason":"end_turn","usage":{"input_tokens":42,"output_tokens":17}}`

func newTestLLM(t *testing.T, h http.HandlerFunc, mutate func(*AnthropicConfig)) *AnthropicLLM {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	cfg := AnthropicConfig{APIKey: "test-key", BaseURL: srv.URL, Timeout: 2 * time.Second}
	if mutate != nil {
		mutate(&cfg)
	}
	return NewAnthropicLLM(cfg)
}

func TestAnthropic_SuccessSendsExpectedRequestAndExtractsTokens(t *testing.T) {
	var gotPath, gotKey, gotVersion string
	var got map[string]any
	llm := newTestLLM(t, func(w http.ResponseWriter, r *http.Request) {
		gotPath, gotKey, gotVersion = r.URL.Path, r.Header.Get("x-api-key"), r.Header.Get("anthropic-version")
		b, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(b, &got)
		_, _ = w.Write([]byte(okBody))
	}, nil)

	resp, err := llm.Complete(context.Background(), Request{UseCase: UseCaseClientSummary, System: "sys", Prompt: "hola", MaxTokens: 500})
	if err != nil {
		t.Fatal(err)
	}
	if resp.Text != "Hola mundo" || resp.InputTokens != 42 || resp.OutputTokens != 17 {
		t.Fatalf("response: %+v", resp)
	}
	if gotPath != "/v1/messages" || gotKey != "test-key" || gotVersion != anthropicVersion {
		t.Errorf("path=%q key=%q version=%q", gotPath, gotKey, gotVersion)
	}
	if got["model"] != DefaultAnthropicModel || got["system"] != "sys" || got["max_tokens"] != float64(500) {
		t.Errorf("body: %v", got)
	}
	for _, banned := range []string{"temperature", "top_p", "top_k", "thinking"} {
		if _, ok := got[banned]; ok {
			t.Errorf("body must not send %q", banned)
		}
	}
	msgs, _ := got["messages"].([]any)
	if len(msgs) != 1 || msgs[0].(map[string]any)["content"] != "hola" {
		t.Errorf("messages: %v", got["messages"])
	}
}

func TestAnthropic_ModelOverrideAndDefaultMaxTokens(t *testing.T) {
	var got map[string]any
	llm := newTestLLM(t, func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(b, &got)
		_, _ = w.Write([]byte(okBody))
	}, func(c *AnthropicConfig) { c.Model = "claude-haiku-5-5" })
	if _, err := llm.Complete(context.Background(), Request{Prompt: "x"}); err != nil {
		t.Fatal(err)
	}
	if got["model"] != "claude-haiku-5-5" || got["max_tokens"] != float64(defaultMaxTokens) {
		t.Errorf("body: %v", got)
	}
}

func TestAnthropic_ErrorClassification(t *testing.T) {
	cases := []struct {
		status    int
		retryable bool
	}{
		{http.StatusTooManyRequests, true},
		{http.StatusInternalServerError, true},
		{http.StatusBadGateway, true},
		{529, true},
		{http.StatusRequestTimeout, true},
		{http.StatusBadRequest, false},
		{http.StatusUnauthorized, false},
		{http.StatusForbidden, false},
		{http.StatusNotFound, false},
		{http.StatusRequestEntityTooLarge, false},
	}
	for _, tc := range cases {
		llm := newTestLLM(t, func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(tc.status)
			_, _ = w.Write([]byte(`{"type":"error","error":{"type":"x","message":"boom"}}`))
		}, nil)
		_, err := llm.Complete(context.Background(), Request{Prompt: "p"})
		if err == nil {
			t.Fatalf("status %d: want error", tc.status)
		}
		if IsRetryable(err) != tc.retryable {
			t.Errorf("status %d: retryable=%v, want %v", tc.status, IsRetryable(err), tc.retryable)
		}
		if !strings.Contains(err.Error(), "boom") {
			t.Errorf("status %d: provider message missing: %v", tc.status, err)
		}
	}
}

func TestAnthropic_ErrorWithoutBodyStillClassified(t *testing.T) {
	llm := newTestLLM(t, func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusBadRequest) }, nil)
	_, err := llm.Complete(context.Background(), Request{Prompt: "p"})
	if err == nil || IsRetryable(err) || !strings.Contains(err.Error(), "http 400") {
		t.Fatalf("err=%v", err)
	}
}

func TestAnthropic_TimeoutIsRetryable(t *testing.T) {
	release := make(chan struct{})
	llm := newTestLLM(t, func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-release:
		case <-r.Context().Done():
		}
	}, func(c *AnthropicConfig) { c.Timeout = 50 * time.Millisecond })
	defer close(release)

	_, err := llm.Complete(context.Background(), Request{Prompt: "p"})
	if err == nil || !IsRetryable(err) {
		t.Fatalf("want retryable timeout error, got %v", err)
	}
}

func TestAnthropic_ContextCancelledIsRetryable(t *testing.T) {
	llm := newTestLLM(t, func(http.ResponseWriter, *http.Request) {}, nil)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := llm.Complete(ctx, Request{Prompt: "p"})
	if err == nil || !IsRetryable(err) {
		t.Fatalf("err=%v", err)
	}
}

func TestAnthropic_RefusalIsPermanent(t *testing.T) {
	llm := newTestLLM(t, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"content":[],"stop_reason":"refusal","usage":{"input_tokens":5,"output_tokens":0}}`))
	}, nil)
	_, err := llm.Complete(context.Background(), Request{Prompt: "p"})
	if err == nil || IsRetryable(err) {
		t.Fatalf("err=%v", err)
	}
}

func TestAnthropic_EmptyTextAndBadJSONAreRetryable(t *testing.T) {
	for _, body := range []string{
		`{"content":[{"type":"thinking","thinking":""}],"stop_reason":"max_tokens","usage":{"input_tokens":5,"output_tokens":9}}`,
		`not json`,
	} {
		llm := newTestLLM(t, func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(body)) }, nil)
		_, err := llm.Complete(context.Background(), Request{Prompt: "p"})
		if err == nil || !IsRetryable(err) {
			t.Errorf("body %q: err=%v", body, err)
		}
	}
}

func TestAnthropic_MissingKeyIsPermanentAndMakesNoRequest(t *testing.T) {
	called := false
	llm := newTestLLM(t, func(http.ResponseWriter, *http.Request) { called = true }, func(c *AnthropicConfig) { c.APIKey = "" })
	_, err := llm.Complete(context.Background(), Request{Prompt: "p"})
	if err == nil || IsRetryable(err) || called {
		t.Fatalf("err=%v called=%v", err, called)
	}
}

func TestAnthropic_ErrorsNeverContainKeyOrPrompt(t *testing.T) {
	llm := newTestLLM(t, func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusInternalServerError) }, nil)
	_, err := llm.Complete(context.Background(), Request{Prompt: "SECRET-PROMPT-CONTENT"})
	if err == nil {
		t.Fatal("want error")
	}
	if strings.Contains(err.Error(), "test-key") || strings.Contains(err.Error(), "SECRET-PROMPT-CONTENT") {
		t.Fatalf("error leaks secrets: %v", err)
	}
	var le *LLMError
	if !errors.As(err, &le) {
		t.Fatalf("want *LLMError, got %T", err)
	}
}

func TestNewAnthropicLLM_Defaults(t *testing.T) {
	l := NewAnthropicLLM(AnthropicConfig{APIKey: "k"})
	if l.cfg.BaseURL != defaultAnthropicBaseURL || l.cfg.Model != "claude-opus-5-5" || l.cfg.Timeout != 30*time.Second || l.cfg.HTTPClient == nil {
		t.Fatalf("defaults: %+v", l.cfg)
	}
}
