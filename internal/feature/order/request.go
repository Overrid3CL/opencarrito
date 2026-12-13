package order

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/mail"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/Overrid3CL/opencarrito/internal/feature/coupon"
	"github.com/Overrid3CL/opencarrito/internal/feature/order/pricing"
	"github.com/Overrid3CL/opencarrito/internal/platform/amount"
	"github.com/Overrid3CL/opencarrito/internal/platform/comunacl"
	"github.com/Overrid3CL/opencarrito/internal/platform/regioncl"
	"github.com/Overrid3CL/opencarrito/internal/platform/rut"
)

const maxOrderBody = 64 << 10

var phonePattern = regexp.MustCompile(`^\+?[0-9]{8,15}$`)

type bodyError struct{ msg string }

func (e *bodyError) Error() string { return e.msg }

type createBody struct {
	Items         []itemBody      `json:"items"`
	Customer      customerBody    `json:"customer"`
	Shipping      shippingBody    `json:"shipping"`
	ExpectedTotal *amount.Minor   `json:"expected_total"`
	Coupon        json.RawMessage `json:"coupon"`
	Invoice       *invoiceBody    `json:"invoice"`
}

type quoteBody struct {
	Items    []itemBody        `json:"items"`
	Shipping quoteShippingBody `json:"shipping"`
	Coupon   json.RawMessage   `json:"coupon"`
}

// quoteShippingBody es el envío de una cotización: el destino lleva solo región
// y comuna, sin calle.
type quoteShippingBody struct {
	Method  string            `json:"method"`
	Address *quoteAddressBody `json:"address"`
}

type quoteAddressBody struct {
	Comuna string `json:"comuna"`
	Region string `json:"region"`
}

const maxCouponLen = 40

// parseCoupon lee `coupon`: ausente o null es «sin cupón»; una cadena de 1 a 40
// caracteres se normaliza (espacios y mayúsculas). Otra forma devuelve ok=false.
func parseCoupon(raw json.RawMessage) (code *string, ok bool) {
	s := bytes.TrimSpace(raw)
	if len(s) == 0 || string(s) == "null" {
		return nil, true
	}
	var str string
	if err := json.Unmarshal(s, &str); err != nil {
		return nil, false
	}
	if n := utf8.RuneCountInString(str); n < 1 || n > maxCouponLen {
		return nil, false
	}
	normalized, _ := coupon.NormalizeCode(str)
	return &normalized, true
}

const couponShapeMessage = "El cupón debe ser un texto de 1 a 40 caracteres."

type itemBody struct {
	ID       string          `json:"id"`
	Quantity int             `json:"quantity"`
	Options  json.RawMessage `json:"options"`
}

const (
	maxItemOptions   = 5
	maxItemOptionLen = 50
)

// parseItemOptions lee items[i].options: un objeto de hasta 5 cadenas de hasta
// 50 caracteres. Ausente o null es «sin opciones». Otra forma devuelve ok=false.
func parseItemOptions(raw json.RawMessage) (map[string]string, bool) {
	s := bytes.TrimSpace(raw)
	if len(s) == 0 || string(s) == "null" {
		return nil, true
	}
	var generic map[string]any
	if err := json.Unmarshal(s, &generic); err != nil || len(generic) > maxItemOptions {
		return nil, false
	}
	out := make(map[string]string, len(generic))
	for k, v := range generic {
		str, isString := v.(string)
		if !isString || utf8.RuneCountInString(k) > maxItemOptionLen || utf8.RuneCountInString(str) > maxItemOptionLen {
			return nil, false
		}
		out[k] = str
	}
	return out, true
}

type customerBody struct {
	Email string `json:"email"`
	Name  string `json:"name"`
	Phone string `json:"phone"`
	RUT   string `json:"rut"`
}

type shippingBody struct {
	Method  string       `json:"method"`
	Address *addressBody `json:"address"`
}

type addressBody struct {
	Line1  string `json:"line1"`
	Line2  string `json:"line2"`
	Comuna string `json:"comuna"`
	Region string `json:"region"`
}

func parseCreate(r *http.Request) (CreateInput, map[string]string, error) {
	body, err := readCreateBody(r)
	if err != nil {
		return CreateInput{}, nil, err
	}
	fields := map[string]string{}
	items := validateItems(body.Items, fields)

	email := strings.ToLower(strings.TrimSpace(body.Customer.Email))
	if email == "" || len(email) > 254 || !sameAddress(email) {
		fields["customer.email"] = "El correo no es válido."
	}
	name := strings.TrimSpace(body.Customer.Name)
	if name == "" || utf8.RuneCountInString(name) > 120 {
		fields["customer.name"] = "El nombre debe tener entre 1 y 120 caracteres."
	}
	phone := strings.ReplaceAll(body.Customer.Phone, " ", "")
	if phone != "" && !phonePattern.MatchString(phone) {
		fields["customer.phone"] = "El teléfono debe tener entre 8 y 15 dígitos."
	}
	rutValue := ""
	if strings.TrimSpace(body.Customer.RUT) != "" {
		normalized, err := rut.Normalize(body.Customer.RUT)
		if err != nil {
			fields["customer.rut"] = "El RUT no es válido."
		} else {
			rutValue = normalized
		}
	}

	method := validateShippingMethod(body.Shipping.Method, fields)
	var addr *Address
	if method == "delivery" {
		if body.Shipping.Address == nil {
			fields["shipping.address"] = "La dirección es obligatoria para el despacho."
		} else {
			a := body.Shipping.Address
			line1 := strings.TrimSpace(a.Line1)
			line2 := strings.TrimSpace(a.Line2)
			if line1 == "" || utf8.RuneCountInString(line1) > 200 {
				fields["shipping.address.line1"] = "La dirección debe tener entre 1 y 200 caracteres."
			}
			if utf8.RuneCountInString(line2) > 200 {
				fields["shipping.address.line2"] = "El complemento admite hasta 200 caracteres."
			}
			if !regioncl.Valid(a.Region) {
				fields["shipping.address.region"] = "La región no es válida."
			}
			comuna := validateComuna(a.Region, a.Comuna, fields)
			addr = &Address{Line1: line1, Line2: line2, Comuna: comuna.Name, ComunaCode: comuna.Code, Region: a.Region}
		}
	}
	if body.ExpectedTotal == nil {
		fields["expected_total"] = "El total esperado debe ser un entero en pesos."
	}
	couponCode, couponOK := parseCoupon(body.Coupon)
	if !couponOK {
		fields["coupon"] = couponShapeMessage
	}
	invoice := parseInvoice(body.Invoice, fields)
	if len(fields) > 0 {
		return CreateInput{}, fields, nil
	}
	return CreateInput{
		Items:          items,
		Customer:       Customer{Email: email, Name: name, Phone: phone, RUT: rutValue},
		ShippingMethod: method,
		Address:        addr,
		ExpectedTotal:  *body.ExpectedTotal,
		Coupon:         couponCode,
		Invoice:        invoice,
	}, nil, nil
}

// validateComuna resuelve la comuna de una dirección de despacho contra la
// lista oficial de la región y devuelve la comuna con su nombre oficial y su
// código. Si no corresponde anota el error en shipping.address.comuna. Es el
// único lugar que valida la comuna de una dirección.
func validateComuna(region, raw string, fields map[string]string) comunacl.Comuna {
	const key = "shipping.address.comuna"
	name := strings.TrimSpace(raw)
	if name == "" || utf8.RuneCountInString(name) > 80 {
		fields[key] = "La comuna debe tener entre 1 y 80 caracteres."
		return comunacl.Comuna{}
	}
	if !regioncl.Valid(region) {
		// La región ya tiene su propio error; sin región no hay contra qué comparar.
		return comunacl.Comuna{}
	}
	c, ok := comunacl.Find(region, name)
	if !ok {
		fields[key] = "La comuna no pertenece a la región."
		return comunacl.Comuna{}
	}
	return c
}

func parseQuote(r *http.Request) (QuoteInput, map[string]string, error) {
	body, err := readQuoteBody(r)
	if err != nil {
		return QuoteInput{}, nil, err
	}
	fields := map[string]string{}
	items := validateItems(body.Items, fields)
	method := validateShippingMethod(body.Shipping.Method, fields)
	var dest Destination
	if method == "delivery" {
		if a := body.Shipping.Address; a == nil {
			fields["shipping.address"] = "La dirección es obligatoria para el despacho."
		} else {
			if !regioncl.Valid(a.Region) {
				fields["shipping.address.region"] = "La región no es válida."
			}
			comuna := validateComuna(a.Region, a.Comuna, fields)
			dest = Destination{Region: a.Region, ComunaCode: comuna.Code}
		}
	}
	couponCode, couponOK := parseCoupon(body.Coupon)
	if !couponOK {
		fields["coupon"] = couponShapeMessage
	}
	if len(fields) > 0 {
		return QuoteInput{}, fields, nil
	}
	return QuoteInput{Items: items, ShippingMethod: method, Destination: dest, Coupon: couponCode}, nil, nil
}

func validateItems(raw []itemBody, fields map[string]string) []pricing.Line {
	if n := len(raw); n < 1 || n > 100 {
		fields["items"] = "Envía entre 1 y 100 productos."
	}
	items := make([]pricing.Line, 0, len(raw))
	for i, it := range raw {
		prefix := "items[" + itoa(i) + "]"
		if utf8.RuneCountInString(it.ID) < 1 || utf8.RuneCountInString(it.ID) > 100 {
			fields[prefix+".id"] = "El identificador debe tener entre 1 y 100 caracteres."
		}
		if it.Quantity < 1 || it.Quantity > 999 {
			fields[prefix+".quantity"] = "La cantidad debe ser un entero entre 1 y 999."
		}
		opts, ok := parseItemOptions(it.Options)
		if !ok {
			fields[prefix+".options"] = "Las opciones deben ser un objeto de hasta 5 textos de hasta 50 caracteres."
		}
		items = append(items, pricing.Line{ProductID: it.ID, Quantity: it.Quantity, Options: opts})
	}
	return items
}

func validateShippingMethod(method string, fields map[string]string) string {
	if method != "delivery" && method != "pickup" {
		fields["shipping.method"] = "El método de entrega debe ser delivery o pickup."
	}
	return method
}

func readCreateBody(r *http.Request) (createBody, error) {
	var body createBody
	if err := decodeStrict(r, &body); err != nil {
		return createBody{}, err
	}
	return body, nil
}

func readQuoteBody(r *http.Request) (quoteBody, error) {
	var body quoteBody
	if err := decodeStrict(r, &body); err != nil {
		return quoteBody{}, err
	}
	return body, nil
}

func decodeStrict(r *http.Request, dst any) error {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return &bodyError{msg: "El cuerpo no es un pedido válido."}
	}
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return &bodyError{msg: "El cuerpo no es un pedido válido."}
	}
	return nil
}

func sameAddress(email string) bool {
	addr, err := mail.ParseAddress(email)
	if err != nil {
		return false
	}
	return addr.Address == email
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [8]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}
