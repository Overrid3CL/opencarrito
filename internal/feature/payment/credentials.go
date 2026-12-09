package payment

import (
	"errors"
	"strings"
	"unicode/utf8"
)

// CredentialField describes one credential a gateway needs.
type CredentialField struct {
	Key    string // "api_key"
	Label  string // "API Key"
	Secret bool   // true → input type=password, never hinted
	Hint   bool   // true → its last 4 characters are stored as the hint
}

// Configurable is an OPTIONAL interface for gateways with per-store credentials.
type Configurable interface {
	CredentialFields() []CredentialField
}

// LiveGate is an OPTIONAL interface. A gateway that implements it and returns
// false cannot be enabled in live mode.
type LiveGate interface {
	LiveReady() bool
}

// LiveAvailable reports whether g may be enabled in live mode: true unless g
// implements LiveGate and LiveReady() is false.
func LiveAvailable(g Gateway) bool {
	if g == nil {
		return false
	}
	lg, ok := g.(LiveGate)
	if !ok {
		return true
	}
	return lg.LiveReady()
}

// ErrLiveNotVerified se devuelve al intentar habilitar en modo real una pasarela
// que todavía no está verificada para cobros reales.
var ErrLiveNotVerified = errors.New("payment: gateway not verified for live mode")

// ErrCredentialsMissing se devuelve al habilitar un modo sin credenciales completas.
var ErrCredentialsMissing = errors.New("payment: credentials missing")

// ErrSecretsKeyMissing se devuelve al guardar sin OPENCARRITO_SECRETS_KEY.
var ErrSecretsKeyMissing = errors.New("payment: secrets key missing")

// ErrGatewayUnknown se devuelve cuando la pasarela no está en el registro o no
// admite credenciales por tienda.
var ErrGatewayUnknown = errors.New("payment: unknown gateway")

// Status is what the panel may see: never the credentials.
type Status struct {
	Gateway, Label string
	Livemode       bool
	Configured     bool
	Enabled        bool
	Hint           string // "••••1a2b" or ""
}

func modeName(livemode bool) string {
	if livemode {
		return "live"
	}
	return "test"
}

func credentialContext(orgID, gateway string, livemode bool) string {
	return orgID + ":" + gateway + ":" + modeName(livemode)
}

func validateCredentials(fields []CredentialField, creds map[string]string) error {
	invalid := map[string]string{}
	for _, f := range fields {
		v, ok := creds[f.Key]
		switch {
		case !ok || v == "":
			invalid[f.Key] = "Este campo es obligatorio."
		case strings.TrimSpace(v) != v:
			invalid[f.Key] = "No puede empezar ni terminar con espacios."
		case utf8.RuneCountInString(v) > 500:
			invalid[f.Key] = "Debe tener entre 1 y 500 caracteres."
		}
	}
	if len(invalid) > 0 {
		return &ValidationError{Fields: invalid}
	}
	return nil
}

func storedCredentials(fields []CredentialField, creds map[string]string) map[string]string {
	out := make(map[string]string, len(fields))
	for _, f := range fields {
		out[f.Key] = creds[f.Key]
	}
	return out
}

func hintFromFields(fields []CredentialField, creds map[string]string, passed string) string {
	computed := ""
	for _, f := range fields {
		if !f.Hint {
			continue
		}
		computed = publicHint(creds[f.Key])
		break
	}
	chosen := computed
	if chosen == "" && passed != "" && !hintLeaks(passed, fields, creds) {
		chosen = passed
	}
	if hintLeaks(chosen, fields, creds) {
		return ""
	}
	return chosen
}

func publicHint(value string) string {
	runes := []rune(value)
	if len(runes) == 0 {
		return ""
	}
	tail := runes
	if len(runes) > 4 {
		tail = runes[len(runes)-4:]
	}
	return "••••" + string(tail)
}

func hintLeaks(hint string, fields []CredentialField, creds map[string]string) bool {
	if hint == "" {
		return false
	}
	for _, f := range fields {
		if !f.Secret {
			continue
		}
		secret := creds[f.Key]
		if secret != "" && strings.Contains(hint, secret) {
			return true
		}
	}
	return false
}

func credentialsComplete(fields []CredentialField, creds map[string]string) bool {
	if len(fields) == 0 || creds == nil {
		return false
	}
	for _, f := range fields {
		if strings.TrimSpace(creds[f.Key]) == "" {
			return false
		}
	}
	return true
}
