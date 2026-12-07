package mail

import (
	"context"
)

type Mailer interface {
	Send(ctx context.Context, msg Message) error
}
