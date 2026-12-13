package store_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func storeForm(invoice string) url.Values {
	v := url.Values{
		"public_name": {"Poleras Ñuñoa"}, "delivery_enabled": {"1"}, "shipping_flat_cost": {"0"},
	}
	if invoice != "" {
		v.Set("invoice_enabled", invoice)
	}
	return v
}

// Escenario «Tienda existente» de specs/datos-factura: una tienda creada antes
// del cambio (fila sin la columna nueva) no ofrece factura.
func TestStore_InvoiceTiendaExistenteNoOfreceFactura(t *testing.T) {
	db := setupDB(t)
	orgID, userID := seedNamedOrg(t, db, "Poleras Ñuñoa")
	// Una fila escrita sin mencionar invoice_enabled, como las de antes de la 370.
	if _, err := db.Exec(`INSERT INTO stores (org_id, public_name, created_at, updated_at) VALUES ($1, 'Vieja', now(), now())`, orgID); err != nil {
		t.Fatal(err)
	}
	st, err := newService(db).Get(ownerCtx(orgID, userID), orgID)
	if err != nil {
		t.Fatal(err)
	}
	if st.InvoiceEnabled {
		t.Fatal("una tienda existente no debe ofrecer factura")
	}
}

// Escenario «Activar»: el formulario guarda la opción y la tienda la informa.
func TestStore_InvoiceActivar(t *testing.T) {
	db := setupDB(t)
	orgID, userID := seedNamedOrg(t, db, "Poleras Ñuñoa")
	svc := newService(db)
	h := settingsRouter(svc, "admin", userID)

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, settingsReq(http.MethodGet, "/settings/store/", orgID, nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "invoiceEnabled") {
		t.Fatalf("show %d: la página no trae invoiceEnabled: %s", rec.Code, rec.Body.String())
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, settingsReq(http.MethodPost, "/settings/store/", orgID, storeForm("1")))
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("guardar %d: %s", rec.Code, rec.Body.String())
	}
	st, err := svc.Get(ownerCtx(orgID, userID), orgID)
	if err != nil {
		t.Fatal(err)
	}
	if !st.InvoiceEnabled {
		t.Fatal("la opción no quedó activa")
	}

	// Desmarcar la casilla (el navegador no envía el campo) la apaga.
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, settingsReq(http.MethodPost, "/settings/store/", orgID, storeForm("")))
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("guardar %d: %s", rec.Code, rec.Body.String())
	}
	if st, _ = svc.Get(ownerCtx(orgID, userID), orgID); st.InvoiceEnabled {
		t.Fatal("la opción no se apagó")
	}
}

// Escenario «Sin permiso»: un miembro sin store.manage recibe 403 y la opción no cambia.
func TestStore_InvoiceSinPermiso(t *testing.T) {
	db := setupDB(t)
	orgID, userID := seedNamedOrg(t, db, "Poleras Ñuñoa")
	svc := newService(db)
	// La tienda ya existe y la opción está apagada.
	if _, err := svc.Ensure(ownerCtx(orgID, userID), ownerScope(orgID, userID)); err != nil {
		t.Fatal(err)
	}
	h := settingsRouter(svc, "member", userID)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, settingsReq(http.MethodPost, "/settings/store/", orgID, storeForm("1")))
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status %d, quiero 403", rec.Code)
	}
	st, err := svc.Get(ownerCtx(orgID, userID), orgID)
	if err != nil {
		t.Fatal(err)
	}
	if st.InvoiceEnabled {
		t.Fatal("un miembro sin permiso activó la factura")
	}
}
