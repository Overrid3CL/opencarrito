package mail

import (
	"context"
	"log/slog"
)

type LogMailer struct{}

func NewLogMailer() *LogMailer {
	return &LogMailer{}
}

func (m *LogMailer) Send(ctx context.Context, msg Message) error {
	// Never log the body: transactional emails carry magic links, reset tokens
	// and PII. Log only non-sensitive metadata (CFG-01).
	slog.InfoContext(ctx, "mail sent (stub)",
		"to", msg.To,
		"subject", msg.Subject,
		"body_bytes", len(msg.Body),
	)
	return nil
}
