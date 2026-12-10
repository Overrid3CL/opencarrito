package payment

import "github.com/Overrid3CL/opencarrito/internal/platform/permission"

// PermManage protege Configuración → Pagos. Lo tienen owner y admin.
const PermManage = "payment.manage"

func init() {
	permission.Register(permission.Definition{
		Key:        PermManage,
		Label:      "Configurar pagos",
		Group:      "payment",
		GroupLabel: "Pagos",
	})
}
