package inertia

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/Overrid3CL/opencarrito/internal/platform/flash"
	"github.com/getsentry/sentry-go"
	gonertia "github.com/romsar/gonertia/v2"
)

func getEngine() *gonertia.Inertia {
	mu.RLock()
	defer mu.RUnlock()
	return engine
}

// Render returns an Inertia page response.
func Render(w http.ResponseWriter, r *http.Request, component string, props gonertia.Props) error {
	i := getEngine()
	if i == nil {
		slog.Error("inertia not initialized")
		http.Error(w, "inertia not configured", http.StatusInternalServerError)
		return nil
	}
	if props == nil {
		props = gonertia.Props{}
	}
	return i.Render(w, r, component, props)
}

// Redirect performs an Inertia-aware redirect.
func Redirect(w http.ResponseWriter, r *http.Request, url string, status ...int) {
	if i := getEngine(); i != nil {
		i.Redirect(w, r, url, status...)
		return
	}
	http.Redirect(w, r, url, firstStatus(status, http.StatusFound))
}

// Back redirects to the referer.
func Back(w http.ResponseWriter, r *http.Request) {
	if i := getEngine(); i != nil {
		i.Back(w, r)
		return
	}
	http.Redirect(w, r, r.Referer(), http.StatusFound)
}

// Location external redirect for Inertia (409).
func Location(w http.ResponseWriter, r *http.Request, url string) {
	if i := getEngine(); i != nil {
		i.Location(w, r, url)
		return
	}
	http.Redirect(w, r, url, http.StatusFound)
}

// SetFlash stores a one-shot flash message via cookie. Pass an optional second string as description.
func SetFlash(w http.ResponseWriter, cfg config.Config, kind flash.Kind, message string, description ...string) {
	flash.SetCookie(w, cfg, kind, message, description...)
}

// FlashValidation stores validation errors for the next request (via flash provider).
func FlashValidation(ctx context.Context, errors map[string]string) {
	if flashP == nil || len(errors) == 0 {
		return
	}
	ve := make(gonertia.ValidationErrors, len(errors))
	for k, v := range errors {
		ve[k] = v
	}
	_ = flashP.FlashErrors(ctx, ve)
}

// ValidationError renders 422 with validation errors on the same page.
func ValidationError(w http.ResponseWriter, r *http.Request, component string, props gonertia.Props, errors map[string]string) error {
	i := getEngine()
	if i == nil {
		http.Error(w, "inertia not configured", http.StatusInternalServerError)
		return nil
	}
	if props == nil {
		props = gonertia.Props{}
	}
	ctx := gonertia.AddValidationErrors(r.Context(), toValidationErrors(errors))
	r = r.WithContext(ctx)
	w.WriteHeader(http.StatusUnprocessableEntity)
	return i.Render(w, r, component, props)
}

func toValidationErrors(errors map[string]string) gonertia.ValidationErrors {
	ve := make(gonertia.ValidationErrors, len(errors))
	for k, v := range errors {
		ve[k] = v
	}
	return ve
}

func RenderNotFound(w http.ResponseWriter, r *http.Request) {
	renderError(w, r, http.StatusNotFound, "Errors/NotFound", nil)
}

func RenderForbidden(w http.ResponseWriter, r *http.Request, message string) {
	props := gonertia.Props{}
	if message != "" {
		props["message"] = message
	}
	renderError(w, r, http.StatusForbidden, "Errors/Forbidden", props)
}

func RenderUnauthorized(w http.ResponseWriter, r *http.Request, message, loginURL string) {
	props := gonertia.Props{}
	if message != "" {
		props["message"] = message
	}
	if loginURL != "" {
		props["loginUrl"] = loginURL
	}
	renderError(w, r, http.StatusUnauthorized, "Errors/Unauthorized", props)
}

// RenderServerError muestra la página de error 500.
//
// Prefiere RenderServerErrorErr cuando tengas el error a mano: esta variante
// deja constancia de QUE hubo un 500 y en qué ruta, pero no de por qué.
func RenderServerError(w http.ResponseWriter, r *http.Request) {
	RenderServerErrorErr(w, r, nil)
}

// RenderServerErrorErr muestra la página de error 500 y deja rastro del fallo.
//
// El error se registra con slog y, si hay un hub de Sentry en el contexto, se
// reporta (sentryhttp solo captura panics, así que estos 500 "ordenados" eran
// invisibles). Al usuario nunca se le muestra el detalle del error.
func RenderServerErrorErr(w http.ResponseWriter, r *http.Request, err error) {
	// El id se lee de la cabecera de RESPUESTA, donde el middleware RequestID
	// lo deja. El contexto también lo tiene, pero httpx importa este paquete y
	// leerlo de ahí cerraría un ciclo de imports.
	rid := w.Header().Get("X-Request-ID")
	attrs := []any{"path", r.URL.Path, "method", r.Method}
	if rid != "" {
		attrs = append(attrs, "request_id", rid)
	}
	if err != nil {
		attrs = append(attrs, "err", err)
	}
	slog.Error("http 500", attrs...)

	if hub := sentry.GetHubFromContext(r.Context()); hub != nil {
		hub.WithScope(func(scope *sentry.Scope) {
			scope.SetTag("route", r.URL.Path)
			if rid != "" {
				scope.SetTag("request_id", rid)
			}
			if err != nil {
				hub.CaptureException(err)
				return
			}
			hub.CaptureMessage("http 500 sin error adjunto: " + r.Method + " " + r.URL.Path)
		})
	}

	renderError(w, r, http.StatusInternalServerError, "Errors/ServerError", nil)
}

func RenderTooManyRequests(w http.ResponseWriter, r *http.Request, retryAfter string) {
	props := gonertia.Props{}
	if retryAfter != "" {
		props["retryAfter"] = retryAfter
	}
	renderError(w, r, http.StatusTooManyRequests, "Errors/TooManyRequests", props)
}

func renderError(w http.ResponseWriter, r *http.Request, status int, component string, props gonertia.Props) {
	w.WriteHeader(status)
	_ = Render(w, r, component, props)
}

func assetVersion() (string, error) {
	data, err := readManifest()
	if err != nil {
		return "dev", err
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:8]), nil
}

func firstStatus(status []int, def int) int {
	if len(status) > 0 {
		return status[0]
	}
	return def
}

// IsInertiaRequest reports whether the request is from Inertia client.
func IsInertiaRequest(r *http.Request) bool {
	return gonertia.IsInertiaRequest(r)
}

// PropsFromForm builds validation-friendly props merge.
func Props(data map[string]any) gonertia.Props {
	return gonertia.Props(data)
}

// DecodeJSON decodes JSON body into v.
func DecodeJSON(r *http.Request, v any) error {
	return json.NewDecoder(r.Body).Decode(v)
}
