package coupon_test

import (
	"errors"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/feature/coupon"
)

func TestAislamientoEntreOrganizaciones(t *testing.T) {
	a := newEnv(t)
	b := newEnv(t)
	c := a.create(t, percentInput("VERANO10", 10))
	ctxB, scB := b.ctx()

	if _, err := b.svc.Get(ctxB, b.orgID, c.ID); !errors.Is(err, coupon.ErrNotFound) {
		t.Fatalf("B leyó el cupón de A: %v", err)
	}
	if _, err := b.svc.FindByCode(ctxB, b.orgID, "VERANO10"); !errors.Is(err, coupon.ErrNotFound) {
		t.Fatalf("B encontró el código de A: %v", err)
	}
	if _, err := b.svc.Update(ctxB, scB, c.ID, percentInput("", 99)); !errors.Is(err, coupon.ErrNotFound) {
		t.Fatalf("B editó el cupón de A: %v", err)
	}
	if _, err := b.svc.SetEnabled(ctxB, scB, c.ID, false); !errors.Is(err, coupon.ErrNotFound) {
		t.Fatalf("B deshabilitó el cupón de A: %v", err)
	}
	items, err := b.svc.List(ctxB, b.orgID)
	if err != nil || len(items) != 0 {
		t.Fatalf("la lista de B trae %+v (%v)", items, err)
	}

	ctxA, _ := a.ctx()
	got, err := a.svc.Get(ctxA, a.orgID, c.ID)
	if err != nil || got.Value != 10 || !got.Enabled {
		t.Fatalf("el cupón de A cambió: %+v %v", got, err)
	}
	// El mismo código puede existir en las dos organizaciones.
	b.create(t, percentInput("VERANO10", 50))
	got, err = a.svc.FindByCode(ctxA, a.orgID, "VERANO10")
	if err != nil || got.Value != 10 {
		t.Fatalf("A ve %+v %v", got, err)
	}
}
