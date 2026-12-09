package outbox_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/feature/outbox"
	"github.com/Overrid3CL/opencarrito/internal/platform/mail"
)

type recMailer struct {
	sent []mail.Message
	err  error
}

func (m *recMailer) Send(_ context.Context, msg mail.Message) error {
	if m.err != nil {
		return m.err
	}
	m.sent = append(m.sent, msg)
	return nil
}

func TestEmailSender_CuerpoHTML(t *testing.T) {
	cases := []struct {
		name string
		body string
	}{
		{"doctype en minúsculas", "<!doctype html><p>Hola</p>"},
		{"mayúsculas y espacios delante", " \n<!DOCTYPE html><p>Hola</p>"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := &recMailer{}
			_, err := outbox.NewEmailSender(m).Send(context.Background(), outbox.SendMessage{
				Recipient: "ana@x.cl", Subject: "Recibimos tu pago", Body: tc.body,
			})
			if err != nil {
				t.Fatal(err)
			}
			if len(m.sent) != 1 {
				t.Fatalf("sent = %+v", m.sent)
			}
			got := m.sent[0]
			if got.To != "ana@x.cl" || got.Subject != "Recibimos tu pago" {
				t.Fatalf("destinatario o asunto = %+v", got)
			}
			if got.HTML != tc.body {
				t.Fatalf("HTML = %q, want the original body", got.HTML)
			}
			if got.Body != "" {
				t.Fatalf("Body = %q, want empty so the mailer derives the text version", got.Body)
			}
		})
	}
}

func TestEmailSender_CuerpoDeTexto(t *testing.T) {
	m := &recMailer{}
	body := "Hola.\nPedido 12 listo."
	_, err := outbox.NewEmailSender(m).Send(context.Background(), outbox.SendMessage{
		Recipient: " ana@x.cl ", Subject: "Asunto", Body: body,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(m.sent) != 1 {
		t.Fatalf("sent = %+v", m.sent)
	}
	got := m.sent[0]
	if got.To != "ana@x.cl" || got.Subject != "Asunto" || got.Body != body || got.HTML != "" {
		t.Fatalf("plain text changed behavior: %+v", got)
	}
}

func TestEmailSender_DeliversThroughMailer(t *testing.T) {
	m := &recMailer{}
	_, err := outbox.NewEmailSender(m).Send(context.Background(), outbox.SendMessage{
		Recipient: " ana@x.cl ", Subject: "Asunto", Body: "Cuerpo",
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(m.sent) != 1 || m.sent[0].To != "ana@x.cl" || m.sent[0].Subject != "Asunto" || m.sent[0].Body != "Cuerpo" {
		t.Fatalf("sent = %+v", m.sent)
	}
}

func TestEmailSender_ErrorClassification(t *testing.T) {
	ctx := context.Background()
	_, err := outbox.NewEmailSender(&recMailer{err: errors.New("resend 503")}).Send(ctx, outbox.SendMessage{Recipient: "a@x.cl", Subject: "s"})
	if err == nil || !outbox.IsRetryable(err) {
		t.Fatalf("mailer failure must be retryable, got %v", err)
	}
	_, err = outbox.NewEmailSender(&recMailer{}).Send(ctx, outbox.SendMessage{Subject: "s"})
	if err == nil || outbox.IsRetryable(err) {
		t.Fatalf("missing recipient must be permanent, got %v", err)
	}
	_, err = outbox.NewEmailSender(&recMailer{}).Send(ctx, outbox.SendMessage{Recipient: "a@x.cl"})
	if err == nil || outbox.IsRetryable(err) {
		t.Fatalf("empty content must be permanent, got %v", err)
	}
	if _, err := outbox.NewEmailSender(nil).Send(ctx, outbox.SendMessage{Recipient: "a@x.cl", Subject: "s"}); err != nil {
		t.Fatalf("nil mailer must fall back to noop: %v", err)
	}
}

func TestLogSender_SucceedsWithProviderID(t *testing.T) {
	res, err := outbox.NewLogSender().Send(context.Background(), outbox.SendMessage{ID: "1", Recipient: "a@x.cl", Body: "secreto"})
	if err != nil || !strings.HasPrefix(res.ProviderMessageID, "log-") {
		t.Fatalf("res=%+v err=%v", res, err)
	}
}

func TestIsRetryable(t *testing.T) {
	base := errors.New("x")
	if outbox.IsRetryable(nil) {
		t.Error("nil is not retryable")
	}
	if !outbox.IsRetryable(base) {
		t.Error("unclassified errors default to retryable")
	}
	if !outbox.IsRetryable(outbox.RetryableError(base)) || outbox.IsRetryable(outbox.PermanentError(base)) {
		t.Error("explicit classification must win")
	}
	wrapped := errors.Join(errors.New("ctx"), outbox.PermanentError(base))
	if outbox.IsRetryable(wrapped) {
		t.Error("classification must survive wrapping")
	}
}

func TestRegistry(t *testing.T) {
	r := outbox.NewRegistry()
	if err := r.Register("Bad Name", outbox.NewLogSender()); err == nil {
		t.Error("invalid channel name must be rejected")
	}
	if err := r.Register("sms", nil); err == nil {
		t.Error("nil sender must be rejected")
	}
	_ = r.Register("sms", outbox.NewLogSender())
	_ = r.Register("email", outbox.NewLogSender())
	if _, ok := r.Get("sms"); !ok {
		t.Error("sms must be registered")
	}
	if _, ok := r.Get("nope"); ok {
		t.Error("unknown channel must not resolve")
	}
	if got := strings.Join(r.Channels(), ","); got != "email,sms" {
		t.Errorf("channels = %q", got)
	}
}

func TestMaskRecipient(t *testing.T) {
	cases := map[string]string{
		"":                 "",
		"maria@empresa.cl": "m***@empresa.cl",
		"  a@x.cl ":        "a***@x.cl",
		"+56912345678":     "***678",
		"1234":             "***",
		"ñandú@x.cl":       "ñ***@x.cl",
	}
	for in, want := range cases {
		if got := outbox.MaskRecipient(in); got != want {
			t.Errorf("MaskRecipient(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestStatus(t *testing.T) {
	for _, s := range outbox.AllStatuses() {
		if !s.Valid() {
			t.Errorf("%s must be valid", s)
		}
	}
	if outbox.Status("bogus").Valid() {
		t.Error("bogus must be invalid")
	}
	if !outbox.StatusFailed.Retryable() || !outbox.StatusDead.Retryable() || outbox.StatusSent.Retryable() || outbox.StatusPending.Retryable() {
		t.Error("only failed and dead are retryable")
	}
}
