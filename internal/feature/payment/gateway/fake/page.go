package fake

import (
	"html/template"
	"net/http"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/feature/payment"
	"github.com/go-chi/chi/v5"
)

var pageTmpl = template.Must(template.New("pago").Parse(`<!DOCTYPE html>
<html lang="es">
<head><meta charset="utf-8"><title>Pago de prueba</title></head>
<body>
<h1>Pago de prueba</h1>
<p>Pedido {{.Number}}</p>
<p>Monto {{.Amount}}</p>
<form method="post">
<button type="submit" name="result" value="approve">Aprobar</button>
<button type="submit" name="result" value="reject">Rechazar</button>
<button type="submit" name="result" value="cancel">Cancelar</button>
</form>
</body>
</html>
`))

type pageData struct {
	Number int64
	Amount string
}

// Mount registra la página bajo /api/dev/fake-gateway.
func (g *Gateway) Mount(r chi.Router) {
	r.Get("/api/dev/fake-gateway/{ref}", g.show)
	r.Post("/api/dev/fake-gateway/{ref}", g.choose)
}

func (g *Gateway) show(w http.ResponseWriter, r *http.Request) {
	ch, ok := g.charge(chi.URLParam(r, "ref"))
	if !ok {
		http.Error(w, "Cobro no encontrado.", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	if err := pageTmpl.Execute(w, pageData{Number: ch.OrderNumber, Amount: ch.Amount.Format()}); err != nil {
		http.Error(w, "No se pudo mostrar el pago.", http.StatusInternalServerError)
	}
}

func (g *Gateway) choose(w http.ResponseWriter, r *http.Request) {
	ref := chi.URLParam(r, "ref")
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Formulario inválido.", http.StatusBadRequest)
		return
	}
	g.mu.Lock()
	ch, ok := g.charges[ref]
	if !ok {
		g.mu.Unlock()
		http.Error(w, "Cobro no encontrado.", http.StatusNotFound)
		return
	}
	now := time.Now().UTC()
	switch r.FormValue("result") {
	case "approve":
		ch.State = payment.ProviderState{Status: payment.ProviderPaid, Amount: ch.Amount, Currency: "CLP", PaidAt: &now}
	case "reject":
		ch.State = payment.ProviderState{Status: payment.ProviderFailed, Amount: ch.Amount, Currency: "CLP", Reason: "rejected"}
	case "cancel":
		ch.State = payment.ProviderState{Status: payment.ProviderCancelled, Amount: ch.Amount, Currency: "CLP", Reason: "cancelled"}
	default:
		g.mu.Unlock()
		http.Error(w, "Resultado desconocido.", http.StatusBadRequest)
		return
	}
	ret := ch.ReturnURL
	g.mu.Unlock()
	http.Redirect(w, r, ret, http.StatusSeeOther)
}

func (g *Gateway) charge(ref string) (charge, bool) {
	g.mu.Lock()
	defer g.mu.Unlock()
	ch, ok := g.charges[ref]
	if !ok {
		return charge{}, false
	}
	return *ch, true
}
