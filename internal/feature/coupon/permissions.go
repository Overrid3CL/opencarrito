package coupon

import "github.com/Overrid3CL/opencarrito/internal/platform/permission"

// PermManage permite ver, crear, editar, habilitar y deshabilitar cupones.
const PermManage = "coupon.manage"

func init() {
	permission.Register(permission.Definition{
		Key:        PermManage,
		Label:      "Gestionar cupones",
		Group:      "coupon",
		GroupLabel: "Cupones",
	})
}
