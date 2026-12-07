package httpx

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// FormMiddleware parses JSON bodies from Inertia (and standard forms) into r.Form / r.PostForm
// so handlers can keep using r.FormValue.
func FormMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// The JSON API (/api/) decodes its own body: do not consume it here.
		if r.Method != http.MethodGet && r.Method != http.MethodHead && r.Method != http.MethodOptions &&
			!strings.HasPrefix(r.URL.Path, "/api/") {
			_ = EnsureForm(r)
		}
		next.ServeHTTP(w, r)
	})
}

// EnsureForm populates r.Form and r.PostForm from the request body or query string.
func EnsureForm(r *http.Request) error {
	if r.Form != nil {
		return nil
	}
	ct := r.Header.Get("Content-Type")
	if strings.HasPrefix(ct, "application/json") {
		return parseJSONForm(r)
	}
	return r.ParseForm()
}

func parseJSONForm(r *http.Request) error {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return err
	}
	_ = r.Body.Close()
	r.Body = http.NoBody
	r.GetBody = nil
	r.ContentLength = 0

	if len(body) == 0 {
		r.PostForm = url.Values{}
	} else {
		var raw map[string]json.RawMessage
		if err := json.Unmarshal(body, &raw); err != nil {
			return err
		}
		post := make(url.Values, len(raw))
		for k, v := range raw {
			if items, isArray, err := jsonArrayFormValues(v); err != nil {
				return fmt.Errorf("field %q: %w", k, err)
			} else if isArray {
				for _, item := range items {
					post.Add(k, item)
				}
				continue
			}
			s, err := jsonValueToFormString(v)
			if err != nil {
				return fmt.Errorf("field %q: %w", k, err)
			}
			post.Set(k, s)
		}
		r.PostForm = post
	}

	r.Form = cloneURLValues(r.URL.Query())
	for k, vs := range r.PostForm {
		r.Form[k] = append(r.Form[k], vs...)
	}
	return nil
}

func jsonArrayFormValues(raw json.RawMessage) ([]string, bool, error) {
	if len(raw) == 0 || string(raw) == "null" {
		return nil, false, nil
	}
	var arr []json.RawMessage
	if err := json.Unmarshal(raw, &arr); err != nil {
		return nil, false, nil
	}
	out := make([]string, 0, len(arr))
	for _, item := range arr {
		s, err := jsonValueToFormString(item)
		if err != nil {
			return nil, true, err
		}
		out = append(out, s)
	}
	return out, true, nil
}

func jsonValueToFormString(raw json.RawMessage) (string, error) {
	if len(raw) == 0 || string(raw) == "null" {
		return "", nil
	}
	var s string
	if err := json.Unmarshal(raw, &s); err == nil {
		return s, nil
	}
	var b bool
	if err := json.Unmarshal(raw, &b); err == nil {
		if b {
			return "1", nil
		}
		return "0", nil
	}
	var n float64
	if err := json.Unmarshal(raw, &n); err == nil {
		return strconv.FormatFloat(n, 'f', -1, 64), nil
	}
	return string(raw), nil
}

func cloneURLValues(v url.Values) url.Values {
	if len(v) == 0 {
		return url.Values{}
	}
	out := make(url.Values, len(v))
	for k, vs := range v {
		out[k] = append([]string(nil), vs...)
	}
	return out
}
