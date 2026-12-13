package shipping_test

import (
	"errors"
	"net/http"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/feature/shipping"
	"github.com/Overrid3CL/opencarrito/internal/feature/store"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgctx"
)

// Escenario «Zona de otra organización».
func TestAislamientoEntreOrganizaciones(t *testing.T) {
	a := newEnv(t)
	b := newEnv(t)
	za := a.create(t, input("Santiago", []string{"RM"}, nil, "", "2990"))
	ctxB, scB := b.ctx()

	if _, err := b.svc.Get(ctxB, scB, za.ID); !errors.Is(err, shipping.ErrNotFound) {
		t.Fatalf("B leyó la zona de A: %v", err)
	}
	if _, err := b.svc.Update(ctxB, scB, za.ID, input("Mía", []string{"VS"}, nil, "", "1")); !errors.Is(err, shipping.ErrNotFound) {
		t.Fatalf("B editó la zona de A: %v", err)
	}
	if err := b.svc.Delete(ctxB, scB, za.ID); !errors.Is(err, shipping.ErrNotFound) {
		t.Fatalf("B borró la zona de A: %v", err)
	}
	if zs, err := b.svc.List(ctxB, scB); err != nil || len(zs) != 0 {
		t.Fatalf("la lista de B trae %+v (%v)", zs, err)
	}
	if z, err := b.svc.ResolveZone(ctxB, b.orgID, "RM", "13101"); err != nil || z != nil {
		t.Fatalf("B resolvió con zonas de A: %+v %v", z, err)
	}
	// B no puede activar el modo por zonas con las zonas de A.
	if err := b.svc.SetMode(ctxB, scB, store.ShippingModeZones); !errors.Is(err, shipping.ErrNoZones) {
		t.Fatalf("modo de B: %v", err)
	}
	// La misma área y el mismo nombre pueden existir en las dos organizaciones.
	b.create(t, input("Santiago", []string{"RM"}, nil, "", "1"))
	ctxA, scA := a.ctx()
	got, err := a.svc.Get(ctxA, scA, za.ID)
	if err != nil || got.Rates[0].Price != 2990 || got.Name != "Santiago" {
		t.Fatalf("la zona de A cambió: %+v %v", got, err)
	}
	if z, _ := a.svc.ResolveZone(ctxA, a.orgID, "RM", "13101"); z == nil || z.Tiers[0].Price != 2990 {
		t.Fatalf("A resolvió %+v", z)
	}
}

func TestPanelDeOtraOrganizacionDa404(t *testing.T) {
	a := newEnv(t)
	b := newEnv(t)
	za := a.create(t, input("Santiago", []string{"RM"}, nil, "", "2990"))
	h := b.router(orgctx.RoleOwner)
	if rec := b.request(h, http.MethodGet, "/settings/shipping/zones/"+za.ID+"/edit", nil); rec.Code != http.StatusNotFound {
		t.Fatalf("editar ajena: %d", rec.Code)
	}
	if rec := b.request(h, http.MethodPost, "/settings/shipping/zones/"+za.ID, zoneForm("X")); rec.Code != http.StatusNotFound {
		t.Fatalf("guardar ajena: %d", rec.Code)
	}
	if rec := b.request(h, http.MethodPost, "/settings/shipping/zones/"+za.ID+"/delete", nil); rec.Code != http.StatusNotFound {
		t.Fatalf("borrar ajena: %d", rec.Code)
	}
}
