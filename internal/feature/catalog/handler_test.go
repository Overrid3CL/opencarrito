package catalog_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/feature/catalog"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgctx"
	testdb "github.com/Overrid3CL/opencarrito/internal/platform/testutil/db"
)

func TestPanel_CatalogoVacio(t *testing.T) {
	db := setupDB(t)
	orgID, userID := testdb.SeedOrg(t, db)
	h := panelRouter(newService(db), orgctx.RoleMember, userID, nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, panelGet("/catalog", orgID))
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d %s", rec.Code, rec.Body.String())
	}
	body := rec.Body.String()
	if !strings.Contains(body, "se sincroniza desde tu sitio") || !strings.Contains(body, "/settings/api-keys") {
		t.Fatalf("la página vacía no explica la sincronización: %s", body)
	}
}

func TestPanel_Busqueda(t *testing.T) {
	db := setupDB(t)
	orgID, userID := testdb.SeedOrg(t, db)
	svc := newService(db)
	if _, err := svc.Sync(ownerCtx(orgID, userID), ownerScope(orgID, userID), []catalog.Product{
		product("polera-negra", "Polera negra", 12990),
		product("polera-blanca", "Polera blanca", 11990),
	}); err != nil {
		t.Fatal(err)
	}
	h := panelRouter(svc, orgctx.RoleMember, userID, nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, panelGet("/catalog?q=NEGRA", orgID))
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d %s", rec.Code, rec.Body.String())
	}
	body := rec.Body.String()
	if !strings.Contains(body, "polera-negra") || strings.Contains(body, "polera-blanca") {
		t.Fatalf("la búsqueda no filtró: %s", body)
	}
}

func TestPanel_SinPermiso(t *testing.T) {
	db := setupDB(t)
	orgID, userID := testdb.SeedOrg(t, db)
	h := panelRouter(newService(db), "guest", userID, nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, panelGet("/catalog", orgID))
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status %d, want 403: %s", rec.Code, rec.Body.String())
	}
}
