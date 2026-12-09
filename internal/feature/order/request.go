package order

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/mail"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/Overrid3CL/opencarrito/internal/feature/order/pricing"
	"github.com/Overrid3CL/opencarrito/internal/platform/amount"
	"github.com/Overrid3CL/opencarrito/internal/platform/regioncl"
	"github.com/Overrid3CL/opencarrito/internal/platform/rut"
)

const maxOrderBody = 64 << 10

var phonePattern = regexp.MustCompile(`^\+?[0-9]{8,15}$`)

type bodyError struct{ msg string }

func (e *bodyError) Error() string { return e.msg }

type createBody struct {
	Items         []itemBody    `json:"items"`
	Customer      customerBody  `json:"customer"`
	Shipping      shippingBody  `json:"shipping"`
	ExpectedTotal *amount.Minor `json:"expected_total"`
}

type itemBody struct {
	ID       string `json:"id"`
	Quantity int    `json:"quantity"`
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
	body, err := readBody(r)
	if err != nil {
		return CreateInput{}, nil, err
	}
	fields := map[string]string{}
	if n := len(body.Items); n < 1 || n > 100 {
		fields["items"] = "Envía entre 1 y 100 productos."
	}
	items := make([]pricing.Line, 0, len(body.Items))
	for i, it := range body.Items {
		prefix := "items[" + itoa(i) + "]"
		if utf8.RuneCountInString(it.ID) < 1 || utf8.RuneCountInString(it.ID) > 100 {
			fields[prefix+".id"] = "El identificador debe tener entre 1 y 100 caracteres."
		}
		if it.Quantity < 1 || it.Quantity > 999 {
			fields[prefix+".quantity"] = "La cantidad debe ser un entero entre 1 y 999."
		}
		items = append(items, pricing.Line{ProductID: it.ID, Quantity: it.Quantity})
	}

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

	method := body.Shipping.Method
	if method != "delivery" && method != "pickup" {
		fields["shipping.method"] = "El método de entrega debe ser delivery o pickup."
	}
	var addr *Address
	if method == "delivery" {
		if body.Shipping.Address == nil {
			fields["shipping.address"] = "La dirección es obligatoria para el despacho."
		} else {
			a := body.Shipping.Address
			line1 := strings.TrimSpace(a.Line1)
			line2 := strings.TrimSpace(a.Line2)
			comuna := strings.TrimSpace(a.Comuna)
			if line1 == "" || utf8.RuneCountInString(line1) > 200 {
				fields["shipping.address.line1"] = "La dirección debe tener entre 1 y 200 caracteres."
			}
			if utf8.RuneCountInString(line2) > 200 {
				fields["shipping.address.line2"] = "El complemento admite hasta 200 caracteres."
			}
			if comuna == "" || utf8.RuneCountInString(comuna) > 80 {
				fields["shipping.address.comuna"] = "La comuna debe tener entre 1 y 80 caracteres."
			}
			if !regioncl.Valid(a.Region) {
				fields["shipping.address.region"] = "La región no es válida."
			}
			addr = &Address{Line1: line1, Line2: line2, Comuna: comuna, Region: a.Region}
		}
	}
	if body.ExpectedTotal == nil {
		fields["expected_total"] = "El total esperado debe ser un entero en pesos."
	}
	if len(fields) > 0 {
		return CreateInput{}, fields, nil
	}
	return CreateInput{
		Items:          items,
		Customer:       Customer{Email: email, Name: name, Phone: phone, RUT: rutValue},
		ShippingMethod: method,
		Address:        addr,
		ExpectedTotal:  *body.ExpectedTotal,
	}, nil, nil
}

func readBody(r *http.Request) (createBody, error) {
	var body createBody
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&body); err != nil {
		return createBody{}, &bodyError{msg: "El cuerpo no es un pedido válido."}
	}
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return createBody{}, &bodyError{msg: "El cuerpo no es un pedido válido."}
	}
	return body, nil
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
