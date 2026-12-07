package httpx

import (
	"net/http"

	"github.com/Overrid3CL/opencarrito/internal/platform/inertia"
	gonertia "github.com/romsar/gonertia/v2"
)

func RenderPage(w http.ResponseWriter, r *http.Request, title string, component string, props gonertia.Props) error {
	if props == nil {
		props = gonertia.Props{}
	}
	props["title"] = title
	return inertia.Render(w, r, component, props)
}

func RenderAuthPage(w http.ResponseWriter, r *http.Request, title string, component string, props gonertia.Props) error {
	return RenderPage(w, r, title, component, props)
}
