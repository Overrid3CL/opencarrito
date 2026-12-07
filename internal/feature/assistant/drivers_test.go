package assistant

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"
)

func TestFakeLLM_DeterministicWithTokens(t *testing.T) {
	f := NewFakeLLM()
	a, err := f.Complete(context.Background(), Request{UseCase: UseCaseClientSummary, Prompt: "x"})
	if err != nil {
		t.Fatal(err)
	}
	b, _ := f.Complete(context.Background(), Request{UseCase: UseCaseClientSummary, Prompt: "y"})
	if a != b || a.Text != fakeClientSummaryText || a.InputTokens <= 0 || a.OutputTokens <= 0 {
		t.Fatalf("a=%+v b=%+v", a, b)
	}
	g, _ := f.Complete(context.Background(), Request{UseCase: "otro"})
	if g.Text != fakeGenericText {
		t.Fatalf("generic: %+v", g)
	}
}

func TestLogLLM_LogsMetadataNeverPrompt(t *testing.T) {
	var buf bytes.Buffer
	old := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, nil)))
	t.Cleanup(func() { slog.SetDefault(old) })

	resp, err := NewLogLLM().Complete(context.Background(), Request{UseCase: UseCaseClientSummary, Prompt: "DATOS-SECRETOS"})
	if err != nil || resp.Text == "" {
		t.Fatalf("resp=%+v err=%v", resp, err)
	}
	out := buf.String()
	if !strings.Contains(out, "prompt_bytes=14") || strings.Contains(out, "DATOS-SECRETOS") {
		t.Fatalf("log output: %s", out)
	}
}

func TestIsRetryable(t *testing.T) {
	if IsRetryable(nil) {
		t.Error("nil is not retryable")
	}
	if !IsRetryable(NewRetryableError(errors.New("x"))) || IsRetryable(NewPermanentError(errors.New("x"))) {
		t.Error("explicit classification ignored")
	}
	if !IsRetryable(errors.New("unknown")) {
		t.Error("unknown errors default to retryable")
	}
	wrapped := NewPermanentError(errors.New("inner"))
	if IsRetryable(errors.Join(errors.New("ctx"), wrapped)) {
		t.Error("wrapped permanent must stay permanent")
	}
}

func TestMapLLMError(t *testing.T) {
	if mapLLMError(nil) != nil {
		t.Fatal("nil must stay nil")
	}
	var up *UpstreamError
	if err := mapLLMError(NewPermanentError(errors.New("x"))); !errors.As(err, &up) || up.Retryable {
		t.Fatalf("permanent: %v", err)
	}
	if err := mapLLMError(NewRetryableError(errors.New("x"))); !errors.As(err, &up) || !up.Retryable {
		t.Fatalf("retryable: %v", err)
	}
}
