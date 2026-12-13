package order

import (
	"strings"
	"unicode/utf8"

	"github.com/Overrid3CL/opencarrito/internal/platform/regioncl"
	"github.com/Overrid3CL/opencarrito/internal/platform/rut"
)

// Invoice son los datos que el comerciante necesita para emitir una factura.
// Opencarrito no emite el documento: solo los guarda. Son datos personales o
// tributarios: no van a los registros ni a la API pública.
//
// Es también la forma guardada en orders.invoice (JSONB).
type Invoice struct {
	BusinessName string         `json:"business_name"`
	RUT          string         `json:"rut"` // normalizado: 77777777-7
	Activity     string         `json:"activity"`
	Address      InvoiceAddress `json:"address"`
}

// InvoiceAddress es la dirección de la empresa. La comuna se guarda con su
// nombre oficial y su código territorial.
type InvoiceAddress struct {
	Line1      string `json:"line1"`
	Comuna     string `json:"comuna"`
	ComunaCode string `json:"comuna_code"`
	Region     string `json:"region"`
}

const (
	maxInvoiceBusinessName = 200
	maxInvoiceActivity     = 100
	maxInvoiceLine1        = 200

	// Mensaje de la clave `invoice` cuando la tienda no ofrece factura.
	invoiceNotOffered = "La tienda no ofrece factura."
)

// invoiceBody es el objeto `invoice` de la petición. Un campo desconocido hace
// fallar la lectura estricta del cuerpo, como en el resto del pedido.
type invoiceBody struct {
	BusinessName string             `json:"business_name"`
	RUT          string             `json:"rut"`
	Activity     string             `json:"activity"`
	Address      invoiceAddressBody `json:"address"`
}

type invoiceAddressBody struct {
	Line1  string `json:"line1"`
	Comuna string `json:"comuna"`
	Region string `json:"region"`
}

// parseInvoice valida `invoice` y anota los errores con la ruta `invoice.*`. Sin
// datos (nil) devuelve nil: el pedido no pidió factura. La comuna se resuelve
// con la misma función que la del despacho.
func parseInvoice(body *invoiceBody, fields map[string]string) *Invoice {
	if body == nil {
		return nil
	}

	name := strings.TrimSpace(body.BusinessName)
	if name == "" || utf8.RuneCountInString(name) > maxInvoiceBusinessName {
		fields["invoice.business_name"] = "La razón social debe tener entre 1 y 200 caracteres."
	}
	rutValue, err := rut.Normalize(body.RUT)
	if err != nil {
		fields["invoice.rut"] = "El RUT no es válido."
	}
	activity := strings.TrimSpace(body.Activity)
	if activity == "" || utf8.RuneCountInString(activity) > maxInvoiceActivity {
		fields["invoice.activity"] = "El giro debe tener entre 1 y 100 caracteres."
	}
	line1 := strings.TrimSpace(body.Address.Line1)
	if line1 == "" || utf8.RuneCountInString(line1) > maxInvoiceLine1 {
		fields["invoice.address.line1"] = "La dirección debe tener entre 1 y 200 caracteres."
	}
	if !regioncl.Valid(body.Address.Region) {
		fields["invoice.address.region"] = "La región no es válida."
	}
	// validateComuna es el único lugar que valida una comuna; solo cambia la clave del error.
	comunaFields := map[string]string{}
	comuna := validateComuna(body.Address.Region, body.Address.Comuna, comunaFields)
	for _, msg := range comunaFields {
		fields["invoice.address.comuna"] = msg
	}

	return &Invoice{
		BusinessName: name,
		RUT:          rutValue,
		Activity:     activity,
		Address: InvoiceAddress{
			Line1: line1, Comuna: comuna.Name, ComunaCode: comuna.Code, Region: body.Address.Region,
		},
	}
}
