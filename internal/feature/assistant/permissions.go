package assistant

import "github.com/Overrid3CL/opencarrito/internal/platform/permission"

// PermUse permite generar borradores con el asistente de IA. Cada uso gasta
// tokens facturados por el proveedor, por eso no es un permiso abierto a todo
// miembro: lo tienen owner y admin (ver internal/platform/permission/legacy.go).
const PermUse = "assistant.use"

func init() {
	permission.Register(
		permission.Definition{
			Key:        PermUse,
			Label:      "Usar el asistente de IA",
			Group:      "assistant",
			GroupLabel: "Asistente de IA",
		},
	)
}
