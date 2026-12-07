package payment

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"unicode/utf8"
)

const maxPaymentBody = 8 << 10

type startBody struct {
	Gateway   string `json:"gateway"`
	ReturnURL string `json:"return_url"`
}

func parseStart(r *http.Request) (StartInput, error) {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	var body startBody
	if err := dec.Decode(&body); err != nil {
		return StartInput{}, &bodyError{}
	}
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return StartInput{}, &bodyError{}
	}
	return normalizeStart(StartInput{Gateway: body.Gateway, ReturnURL: body.ReturnURL})
}

func normalizeStart(in StartInput) (StartInput, error) {
	fields := map[string]string{}
	gateway := strings.TrimSpace(in.Gateway)
	if gateway == "" || utf8.RuneCountInString(gateway) > 40 {
		fields["gateway"] = "Indica una pasarela de hasta 40 caracteres."
	}
	if msg := validateReturnURL(in.ReturnURL); msg != "" {
		fields["return_url"] = msg
	}
	if len(fields) > 0 {
		return StartInput{}, &ValidationError{Fields: fields}
	}
	in.Gateway = gateway
	return in, nil
}

func validateReturnURL(raw string) string {
	const msg = "Ingresa una URL de retorno http o https de hasta 2000 caracteres."
	if raw == "" || utf8.RuneCountInString(raw) > 2000 {
		return msg
	}
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return msg
	}
	return ""
}
