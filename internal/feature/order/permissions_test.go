package order_test

import (
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/feature/order"
	"github.com/Overrid3CL/opencarrito/internal/platform/permission"
)

func TestPermisoVerPedidos(t *testing.T) {
	if order.PermView != "order.view" {
		t.Fatalf("clave %s", order.PermView)
	}
	for _, def := range permission.All() {
		if def.Key != order.PermView {
			continue
		}
		if def.Label != "Ver pedidos" || def.Group != "order" || def.GroupLabel != "Pedidos" {
			t.Fatalf("definición %+v", def)
		}
		return
	}
	t.Fatal("order.view no está registrado")
}
