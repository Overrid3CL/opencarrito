// Package ordermail arma y encola los correos de un pedido pagado.
package ordermail

import (
	"github.com/Overrid3CL/opencarrito/internal/feature/order"
	"github.com/Overrid3CL/opencarrito/internal/feature/store"
)

// Mail es un correo ya renderizado.
type Mail struct {
	To, Subject, HTML string
}

// Service renders and enqueues the e-mails of a paid order.
//
// orders no está en el boceto de New de design.md. PaidHook lo necesita para
// leer las líneas con order.Service.ItemsTx dentro de la transacción de pago.
type Service struct {
	stores     *store.Service
	orders     *order.Service
	appBaseURL string
}

// New arma el servicio. appBaseURL es el origen del enlace al panel.
func New(stores *store.Service, orders *order.Service, appBaseURL string) *Service {
	return &Service{stores: stores, orders: orders, appBaseURL: appBaseURL}
}
