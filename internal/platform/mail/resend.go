package mail

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/platform/config"
)

const resendAPIURL = "https://api.resend.com/emails"

type ResendMailer struct {
	apiKey string
	from   string
	client *http.Client
}

func NewResendMailer(cfg config.Config) *ResendMailer {
	return &ResendMailer{
		apiKey: cfg.ResendAPIKey,
		from:   cfg.MailFrom,
		client: &http.Client{Timeout: 15 * time.Second},
	}
}

type resendPayload struct {
	From    string `json:"from"`
	To      []string `json:"to"`
	Subject string `json:"subject"`
	HTML    string `json:"html,omitempty"`
	Text    string `json:"text,omitempty"`
}

func (m *ResendMailer) Send(ctx context.Context, msg Message) error {
	if m.apiKey == "" {
		return fmt.Errorf("resend: RESEND_API_KEY is not configured")
	}
	from := strings.TrimSpace(msg.From)
	if from == "" {
		from = m.from
	}
	if from == "" {
		return fmt.Errorf("resend: MAIL_FROM is not configured")
	}
	to := strings.TrimSpace(msg.To)
	if to == "" {
		return fmt.Errorf("resend: recipient is required")
	}
	html := strings.TrimSpace(msg.HTML)
	if html == "" {
		html = strings.TrimSpace(msg.Body)
	}
	text := strings.TrimSpace(msg.Body)
	if text == "" && html != "" {
		text = stripHTML(html)
	}
	payload := resendPayload{
		From:    from,
		To:      []string{to},
		Subject: msg.Subject,
		HTML:    html,
		Text:    text,
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, resendAPIURL, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+m.apiKey)
	req.Header.Set("Content-Type", "application/json")
	resp, err := m.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return fmt.Errorf("resend: status %d: %s", resp.StatusCode, strings.TrimSpace(string(b)))
	}
	return nil
}

func stripHTML(s string) string {
	s = strings.ReplaceAll(s, "<br>", "\n")
	s = strings.ReplaceAll(s, "<br/>", "\n")
	s = strings.ReplaceAll(s, "<br />", "\n")
	s = strings.ReplaceAll(s, "</p>", "\n")
	var b strings.Builder
	inTag := false
	for _, r := range s {
		switch {
		case r == '<':
			inTag = true
		case r == '>':
			inTag = false
		case !inTag:
			b.WriteRune(r)
		}
	}
	return strings.TrimSpace(b.String())
}
