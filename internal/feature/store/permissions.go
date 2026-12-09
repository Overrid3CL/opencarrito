package store

import "github.com/Overrid3CL/opencarrito/internal/platform/permission"

// PermManage protege Configuración → Tienda. Lo tienen owner y admin.
const PermManage = "store.manage"

func init() {
	permission.Register(permission.Definition{
		Key:        PermManage,
		Label:      "Configurar la tienda",
		Group:      "store",
		GroupLabel: "Tienda",
	})
}
