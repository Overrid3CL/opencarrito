package coupon_test

import (
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/feature/coupon"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/permission"
)

func TestPermisoParaGestionarCupones(t *testing.T) {
	if coupon.PermManage != "coupon.manage" {
		t.Fatalf("clave %s", coupon.PermManage)
	}
	found := false
	for _, def := range permission.All() {
		if def.Key == coupon.PermManage {
			found = true
			if def.Label != "Gestionar cupones" || def.Group != "coupon" || def.GroupLabel != "Cupones" || def.OwnerOnly {
				t.Fatalf("definición %+v", def)
			}
		}
	}
	if !found {
		t.Fatal("coupon.manage no está registrado")
	}
}

func TestSoloAdministradoresTienenElPermisoPorDefecto(t *testing.T) {
	for role, want := range map[string]bool{
		orgctx.RoleOwner: true, orgctx.RoleAdmin: true, orgctx.RoleMember: false, orgctx.RoleAPIKey: false,
	} {
		if got := permission.LegacySetForRole(role).Has(coupon.PermManage); got != want {
			t.Errorf("rol %s: %v, quería %v", role, got, want)
		}
	}
}
