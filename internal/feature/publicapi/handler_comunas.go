package publicapi

import (
	"net/http"

	"github.com/Overrid3CL/opencarrito/internal/platform/comunacl"
	"github.com/Overrid3CL/opencarrito/internal/platform/httpx"
	"github.com/Overrid3CL/opencarrito/internal/platform/regioncl"
)

type comunaItem struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

type comunaRegion struct {
	Code    string       `json:"code"`
	Comunas []comunaItem `json:"comunas"`
}

type comunasResponse struct {
	Regions []comunaRegion `json:"regions"`
}

// comunasBody es la respuesta de GET /comunas. La lista es la misma para todas
// las tiendas y no cambia mientras corre el proceso, así que se arma una vez.
var comunasBody = buildComunasBody()

func buildComunasBody() comunasResponse {
	regions := regioncl.All()
	out := comunasResponse{Regions: make([]comunaRegion, 0, len(regions))}
	for _, r := range regions {
		list := comunacl.ByRegion(r.Code)
		items := make([]comunaItem, len(list))
		for i, c := range list {
			items[i] = comunaItem{Code: c.Code, Name: c.Name}
		}
		out.Regions = append(out.Regions, comunaRegion{Code: r.Code, Comunas: items})
	}
	return out
}

// ServeComunas responde GET /api/public/v1/comunas. No depende de la tienda:
// solo se monta tras la clave publicable y el origen permitido, como /config.
func ServeComunas(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Cache-Control", "private, max-age=86400")
	httpx.WriteJSON(w, http.StatusOK, comunasBody)
}
