package mail

import (
	"log/slog"

	"github.com/Overrid3CL/opencarrito/internal/platform/config"
)

func New(cfg config.Config) Mailer {
	switch cfg.MailDriver {
	case "noop":
		return NewNoopMailer()
	case "resend":
		return NewResendMailer(cfg)
	default:
		// The log driver dumps email metadata to stdout and must never be the
		// active driver in production. Fall back to noop so no transactional
		// mail (and no embedded token) is emitted to logs (CFG-01).
		if cfg.IsProduction() {
			slog.Warn("mail: log driver is not allowed in production, falling back to noop",
				"driver", cfg.MailDriver)
			return NewNoopMailer()
		}
		return NewLogMailer()
	}
}
