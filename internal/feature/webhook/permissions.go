package webhook

import "github.com/Overrid3CL/opencarrito/internal/platform/permission"

const PermManage = "webhook.manage"

func init() {
	permission.Register(
		permission.Definition{
			Key:        PermManage,
			Label:      "Gestionar webhooks",
			Group:      "store",
			GroupLabel: "Tienda",
		},
	)
}
