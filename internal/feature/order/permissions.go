package order

import "github.com/Overrid3CL/opencarrito/internal/platform/permission"

const PermView = "order.view"

func init() {
	permission.Register(permission.Definition{
		Key:        PermView,
		Label:      "Ver pedidos",
		Group:      "order",
		GroupLabel: "Pedidos",
	})
}
