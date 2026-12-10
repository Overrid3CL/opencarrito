package order

import "github.com/Overrid3CL/opencarrito/internal/platform/permission"

const (
	PermView   = "order.view"
	PermManage = "order.manage"
)

func init() {
	permission.Register(
		permission.Definition{
			Key:        PermView,
			Label:      "Ver pedidos",
			Group:      "order",
			GroupLabel: "Pedidos",
		},
		permission.Definition{
			Key:        PermManage,
			Label:      "Gestionar pedidos",
			Group:      "order",
			GroupLabel: "Pedidos",
		},
	)
}
