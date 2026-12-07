package mail

import (
	"context"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/platform/config"
)

func TestNew_NoopDriver(t *testing.T) {
	m := New(config.Config{MailDriver: "noop"})
	if _, ok := m.(*NoopMailer); !ok {
		t.Fatalf("New(noop) returned %T, want *NoopMailer", m)
	}
}

func TestNew_DefaultDriver(t *testing.T) {
	m := New(config.Config{MailDriver: ""})
	if m == nil {
		t.Fatal("New(\"\") returned nil, want non-nil Mailer")
	}
}

func TestNoopMailer_SendReturnsNil(t *testing.T) {
	mailer := NewNoopMailer()
	err := mailer.Send(context.Background(), Message{})
	if err != nil {
		t.Fatalf("NoopMailer.Send returned %v, want nil", err)
	}
}

func TestMessage_Fields(t *testing.T) {
	msg := Message{
		From:    "from@example.com",
		To:      "to@example.com",
		Subject: "Hello",
		Body:    "plain text",
		HTML:    "<p>html</p>",
	}
	if msg.From != "from@example.com" {
		t.Errorf("From = %q, want %q", msg.From, "from@example.com")
	}
	if msg.To != "to@example.com" {
		t.Errorf("To = %q, want %q", msg.To, "to@example.com")
	}
	if msg.Subject != "Hello" {
		t.Errorf("Subject = %q, want %q", msg.Subject, "Hello")
	}
	if msg.Body != "plain text" {
		t.Errorf("Body = %q, want %q", msg.Body, "plain text")
	}
	if msg.HTML != "<p>html</p>" {
		t.Errorf("HTML = %q, want %q", msg.HTML, "<p>html</p>")
	}
}
