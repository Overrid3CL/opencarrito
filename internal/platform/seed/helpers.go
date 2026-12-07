package seed

import (
	"github.com/Overrid3CL/opencarrito/internal/platform/modules"
)

// demoOptionalModules lists every togglable module so the demo org can exercise all areas.
func demoOptionalModules() []string {
	return modules.AllOptionalCodes()
}
