package apiv1

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/Overrid3CL/opencarrito/internal/feature/catalog"
	"github.com/Overrid3CL/opencarrito/internal/platform/amount"
)

const (
	maxCatalogBody = 5 << 20 // 5 MiB. No usar maxBodyBytes (1 MiB).
	maxFieldErrors = 50
	maxNameLen     = 200
	maxURLLen      = 2000
	maxDescription = 1000
)

var productIDPattern = regexp.MustCompile(`^[A-Za-z0-9._:-]{1,100}$`)

type validationError struct {
	Fields map[string]string
}

func (e *validationError) Error() string { return "validation_failed" }

func (e *validationError) add(key, msg string) {
	if len(e.Fields) >= maxFieldErrors {
		return
	}
	if _, ok := e.Fields[key]; ok {
		return
	}
	e.Fields[key] = msg
}

type catalogEnvelope struct {
	Products []json.RawMessage `json:"products"`
}

type catalogProductBody struct {
	ID          string          `json:"id"`
	Name        string          `json:"name"`
	Price       json.RawMessage `json:"price"`
	URL         string          `json:"url"`
	ImageURL    string          `json:"image_url"`
	Description string          `json:"description"`
	MaxQuantity json.RawMessage `json:"max_quantity"`
	WeightGrams json.RawMessage `json:"weight_grams"`
	Options     json.RawMessage `json:"options"`
}

// parseCatalog lee y valida el cuerpo de PUT /catalog. No escribe nada.
func parseCatalog(w http.ResponseWriter, r *http.Request) ([]catalog.Product, error) {
	if ct := r.Header.Get("Content-Type"); ct != "" {
		mt, _, err := mime.ParseMediaType(ct)
		if err != nil || mt != "application/json" {
			return nil, &bodyError{http.StatusUnsupportedMediaType, "unsupported_media_type", "Content-Type debe ser application/json."}
		}
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxCatalogBody)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	var env catalogEnvelope
	if err := dec.Decode(&env); err != nil {
		return nil, catalogDecodeError(err)
	}
	if dec.More() {
		return nil, &bodyError{http.StatusBadRequest, "bad_request", "El cuerpo debe contener un único objeto JSON."}
	}
	fields := &validationError{Fields: map[string]string{}}
	if len(env.Products) == 0 {
		fields.add("products", "La lista de productos no puede estar vacía.")
		return nil, fields
	}
	if len(env.Products) > catalog.MaxProducts {
		fields.add("products", "Puedes sincronizar hasta 5000 productos.")
		return nil, fields
	}
	out := make([]catalog.Product, 0, len(env.Products))
	seen := map[string]int{}
	for i, raw := range env.Products {
		p, ok := parseProduct(raw, i, fields)
		if !ok {
			continue
		}
		if _, dup := seen[p.ID]; dup {
			fields.add(fieldPath(i, "id"), "Ese identificador está repetido en la lista.")
			continue
		}
		seen[p.ID] = i
		out = append(out, p)
	}
	if len(fields.Fields) > 0 {
		return nil, fields
	}
	return out, nil
}

func catalogDecodeError(err error) error {
	var tooBig *http.MaxBytesError
	switch {
	case errors.Is(err, io.EOF):
		return &bodyError{http.StatusBadRequest, "bad_request", "El cuerpo de la petición está vacío."}
	case errors.As(err, &tooBig):
		return &bodyError{http.StatusRequestEntityTooLarge, "payload_too_large", "El cuerpo supera 5 MiB."}
	default:
		if msg, ok := unknownFieldMessage(err); ok {
			return &validationError{Fields: map[string]string{"body": msg}}
		}
		return &bodyError{http.StatusBadRequest, "bad_request", "JSON inválido."}
	}
}

func unknownFieldMessage(err error) (string, bool) {
	const marker = `unknown field "`
	s := err.Error()
	i := strings.Index(s, marker)
	if i < 0 {
		return "", false
	}
	rest := s[i+len(marker):]
	j := strings.IndexByte(rest, '"')
	if j < 0 {
		return "", false
	}
	return "La API no define el campo «" + rest[:j] + "».", true
}

func parseProduct(raw json.RawMessage, i int, fields *validationError) (catalog.Product, bool) {
	dec := json.NewDecoder(strings.NewReader(string(raw)))
	dec.DisallowUnknownFields()
	var body catalogProductBody
	if err := dec.Decode(&body); err != nil {
		if msg, ok := unknownFieldMessage(err); ok {
			fields.add(fieldPath(i, ""), msg)
		} else {
			fields.add(fieldPath(i, ""), "El producto no es un objeto JSON válido.")
		}
		return catalog.Product{}, false
	}
	before := len(fields.Fields)
	id := strings.TrimSpace(body.ID)
	if !productIDPattern.MatchString(id) {
		fields.add(fieldPath(i, "id"), "El identificador admite de 1 a 100 caracteres: letras, dígitos y . _ : -.")
	}
	name := strings.TrimSpace(body.Name)
	if name == "" || utf8.RuneCountInString(name) > maxNameLen {
		fields.add(fieldPath(i, "name"), "El nombre admite de 1 a 200 caracteres.")
	}
	price, priceOK := parsePrice(body.Price)
	if !priceOK || price < 1 {
		fields.add(fieldPath(i, "price"), "El precio debe ser un entero en pesos, entre 1 y 999999999999.")
	}
	if !validAbsoluteURL(body.URL) {
		fields.add(fieldPath(i, "url"), "La URL debe ser absoluta, http o https, de hasta 2000 caracteres.")
	}
	if !validAbsoluteURL(body.ImageURL) {
		fields.add(fieldPath(i, "image_url"), "La URL de la imagen debe ser absoluta, http o https, de hasta 2000 caracteres.")
	}
	description := strings.TrimSpace(body.Description)
	if utf8.RuneCountInString(description) > maxDescription {
		fields.add(fieldPath(i, "description"), "La descripción admite hasta 1000 caracteres.")
	}
	maxQ, maxOK := parseMaxQuantity(body.MaxQuantity)
	if !maxOK {
		fields.add(fieldPath(i, "max_quantity"), "La cantidad máxima debe ser un entero entre 1 y 999.")
	}
	weight, weightOK := parseWeightGrams(body.WeightGrams)
	if !weightOK {
		fields.add(fieldPath(i, "weight_grams"), "El peso debe ser un entero en gramos, entre 0 y 1000000.")
	}
	options := parseOptions(body.Options, i, price, priceOK, fields)
	if len(fields.Fields) > before {
		return catalog.Product{}, false
	}
	return catalog.Product{
		ID: id, Name: name, Price: price, URL: strings.TrimSpace(body.URL),
		ImageURL: strings.TrimSpace(body.ImageURL), Description: description, MaxQuantity: maxQ,
		WeightGrams: weight, Options: options,
	}, true
}

func parsePrice(raw json.RawMessage) (amount.Minor, bool) {
	if len(raw) == 0 || string(raw) == "null" {
		return 0, false
	}
	var price amount.Minor
	if err := json.Unmarshal(raw, &price); err != nil {
		return 0, false
	}
	return price, true
}

func parseMaxQuantity(raw json.RawMessage) (*int, bool) {
	if len(raw) == 0 || string(raw) == "null" {
		return nil, true
	}
	s := strings.TrimSpace(string(raw))
	if s == "" || (len(s) > 1 && s[0] == '0') {
		return nil, false
	}
	for _, c := range s {
		if c < '0' || c > '9' {
			return nil, false
		}
	}
	n, err := strconv.Atoi(s)
	if err != nil || n < 1 || n > 999 {
		return nil, false
	}
	return &n, true
}

// parseWeightGrams lee weight_grams: ausente o null vale 0; si no, un entero
// JSON sin signo ni decimales entre 0 y catalog.MaxWeightGrams.
func parseWeightGrams(raw json.RawMessage) (int, bool) {
	if len(raw) == 0 || string(raw) == "null" {
		return 0, true
	}
	s := strings.TrimSpace(string(raw))
	if s == "" || (len(s) > 1 && s[0] == '0') {
		return 0, false
	}
	for _, c := range s {
		if c < '0' || c > '9' {
			return 0, false
		}
	}
	n, err := strconv.Atoi(s)
	if err != nil || n > catalog.MaxWeightGrams {
		return 0, false
	}
	return n, true
}

func validAbsoluteURL(raw string) bool {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return true
	}
	if len(raw) > maxURLLen {
		return false
	}
	u, err := url.Parse(raw)
	if err != nil {
		return false
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return false
	}
	return u.Hostname() != ""
}

func fieldPath(i int, field string) string {
	if field == "" {
		return "products[" + itoa(i) + "]"
	}
	return "products[" + itoa(i) + "]." + field
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [16]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}
