package catalog

import "github.com/Overrid3CL/opencarrito/internal/platform/permission"

func init() {
	permission.Register(permission.Definition{
		Key:        PermView,
		Label:      "Ver el catálogo",
		Group:      "catalog",
		GroupLabel: "Catálogo",
	})
}
