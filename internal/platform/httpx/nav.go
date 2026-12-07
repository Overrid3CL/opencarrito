package httpx

import (
	"github.com/Overrid3CL/opencarrito/internal/platform/inertia"
)

// NavOrgLister re-exports inertia.NavOrgLister for backward compatibility.
type NavOrgLister = inertia.NavOrgLister

// ConfigureNav delegates to inertia.ConfigureNav.
func ConfigureNav(lister NavOrgLister, multitenant bool) {
	inertia.ConfigureNav(lister, multitenant)
}
