package shipping_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/feature/shipping"
	"github.com/Overrid3CL/opencarrito/internal/feature/store"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/scope"
)

func scopeWithout(sc scope.Scope) scope.Scope { return scope.Scope{OrgID: sc.OrgID} }

func fieldsOf(t *testing.T, err error) map[string]string {
	t.Helper()
	var ve *shipping.ValidationError
	if !errors.As(err, &ve) {
		t.Fatalf("se esperaba ValidationError, hay %v", err)
	}
	return ve.Fields
}

// Escenario «Zona con una región completa».
func TestCrearZonaConRegionCompleta(t *testing.T) {
	e := newEnv(t)
	z := e.create(t, input("Santiago", []string{"RM"}, nil, "1000", "2990", "5000", "4990"))
	ctx, sc := e.ctx()
	got, err := e.svc.Get(ctx, sc, z.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "Santiago" || len(got.Areas) != 1 || !got.Areas[0].Whole() || got.Areas[0].Region != "RM" {
		t.Fatalf("zona %+v", got)
	}
	if len(got.Rates) != 2 || *got.Rates[0].MaxWeightGrams != 1000 || got.Rates[0].Price != 2990 || got.Rates[1].Price != 4990 {
		t.Fatalf("tarifas %+v", got.Rates)
	}
	// Una comuna de esa región, en otra zona, es una excepción permitida: ver el escenario de «distintas».
	zone, err := e.svc.ResolveZone(ctx, e.orgID, "RM", "13119")
	if err != nil || zone == nil || zone.Name != "Santiago" || len(zone.Tiers) != 2 {
		t.Fatalf("resolve %+v %v", zone, err)
	}
}

// Escenario «Comuna ya usada».
func TestComunaYaUsadaNombraLaZona(t *testing.T) {
	e := newEnv(t)
	e.create(t, input("Centro", nil, []string{"13101", "13123"}, "5000", "1990"))
	ctx, sc := e.ctx()
	_, err := e.svc.Create(ctx, sc, input("Otra", nil, []string{"13123"}, "5000", "1990"))
	msg := fieldsOf(t, err)["areas"]
	if !strings.Contains(msg, "Providencia ya está en la zona Centro.") {
		t.Fatalf("mensaje %q", msg)
	}
	if zs, _ := e.svc.List(ctx, sc); len(zs) != 1 {
		t.Fatalf("zonas %d", len(zs))
	}
}

func TestRegionCompletaYaUsadaEnOtraZona(t *testing.T) {
	e := newEnv(t)
	e.create(t, input("Santiago", []string{"RM"}, nil, "", "100"))
	ctx, sc := e.ctx()
	_, err := e.svc.Create(ctx, sc, input("Otra", []string{"RM"}, nil, "", "100"))
	if msg := fieldsOf(t, err)["areas"]; !strings.Contains(msg, "(toda la región) ya está en la zona Santiago.") {
		t.Fatalf("mensaje %q", msg)
	}
}

// Escenario «Región completa y comuna de esa región en zonas distintas».
func TestRegionCompletaYComunaEnZonasDistintas(t *testing.T) {
	e := newEnv(t)
	e.create(t, input("Santiago", []string{"RM"}, nil, "", "2990"))
	e.create(t, input("Providencia", nil, []string{"13123"}, "", "1990"))
	ctx, _ := e.ctx()
	z, err := e.svc.ResolveZone(ctx, e.orgID, "RM", "13123")
	if err != nil || z.Name != "Providencia" {
		t.Fatalf("la comuna manda sobre la región: %+v %v", z, err)
	}
	z, err = e.svc.ResolveZone(ctx, e.orgID, "RM", "13119")
	if err != nil || z.Name != "Santiago" {
		t.Fatalf("resto de la región: %+v %v", z, err)
	}
	z, err = e.svc.ResolveZone(ctx, e.orgID, "VS", "05109")
	if err != nil || z != nil {
		t.Fatalf("sin zona: %+v %v", z, err)
	}
}

// Escenario «Zona sin áreas o sin tarifas».
func TestZonaSinAreasOSinTarifas(t *testing.T) {
	e := newEnv(t)
	ctx, sc := e.ctx()
	_, err := e.svc.Create(ctx, sc, input("Vacía", nil, nil, "1000", "100"))
	if fieldsOf(t, err)["areas"] == "" {
		t.Fatal("falta error de áreas")
	}
	_, err = e.svc.Create(ctx, sc, shipping.Input{Name: "Sin tarifas", Regions: []string{"RM"}})
	if fieldsOf(t, err)["rates"] == "" {
		t.Fatal("falta error de tarifas")
	}
	if zs, _ := e.svc.List(ctx, sc); len(zs) != 0 {
		t.Fatal("se guardó una zona inválida")
	}
}

// Escenario «Dos tarifas con el mismo límite».
func TestDosTarifasConElMismoLimite(t *testing.T) {
	e := newEnv(t)
	ctx, sc := e.ctx()
	_, err := e.svc.Create(ctx, sc, input("Z", []string{"RM"}, nil, "1000", "100", "1000", "200"))
	if fieldsOf(t, err)["rates.1.max_weight_grams"] != "Dos tarifas no pueden tener el mismo límite." {
		t.Fatalf("campos %v", fieldsOf(t, err))
	}
	_, err = e.svc.Create(ctx, sc, input("Z", []string{"RM"}, nil, "", "100", "", "200"))
	if fieldsOf(t, err)["rates.1.max_weight_grams"] == "" {
		t.Fatal("dos tarifas sin límite también chocan")
	}
}

func TestValidacionDeCampos(t *testing.T) {
	e := newEnv(t)
	ctx, sc := e.ctx()
	cases := []struct {
		name string
		in   shipping.Input
		key  string
	}{
		{"nombre vacío", input("  ", []string{"RM"}, nil, "1", "1"), "name"},
		{"nombre largo", input(strings.Repeat("a", 61), []string{"RM"}, nil, "1", "1"), "name"},
		{"región inválida", input("Z", []string{"XX"}, nil, "1", "1"), "areas"},
		{"comuna inexistente", input("Z", nil, []string{"99999"}, "1", "1"), "areas"},
		{"límite con puntos", input("Z", []string{"RM"}, nil, "1.000", "1"), "rates.0.max_weight_grams"},
		{"límite negativo", input("Z", []string{"RM"}, nil, "-1", "1"), "rates.0.max_weight_grams"},
		{"límite enorme", input("Z", []string{"RM"}, nil, "100000000001", "1"), "rates.0.max_weight_grams"},
		{"precio vacío", input("Z", []string{"RM"}, nil, "1", ""), "rates.0.price"},
		{"precio decimal", input("Z", []string{"RM"}, nil, "1", "1,5"), "rates.0.price"},
		{"precio enorme", input("Z", []string{"RM"}, nil, "1", "1000000000000"), "rates.0.price"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := e.svc.Create(ctx, sc, c.in)
			if fieldsOf(t, err)[c.key] == "" {
				t.Fatalf("falta error en %s: %v", c.key, fieldsOf(t, err))
			}
		})
	}
	tooMany := input("Z", []string{"RM"}, nil)
	for i := 0; i < 21; i++ {
		tooMany.Rates = append(tooMany.Rates, shipping.RateInput{MaxWeightGrams: strings.Repeat("1", 1) + strings.Repeat("0", i%5) + string(rune('0'+i%10)) + strings.Repeat("7", i/5), Price: "1"})
	}
	if _, err := e.svc.Create(ctx, sc, tooMany); fieldsOf(t, err)["rates"] == "" {
		t.Fatal("más de 20 tarifas debe fallar")
	}
}

func TestNormalizaAreasYOrdenaTarifas(t *testing.T) {
	e := newEnv(t)
	// 13123 sobra porque RM va completa; el duplicado se descarta; el sin límite queda al final.
	z := e.create(t, input("  Mixta  ", []string{"RM", "RM"}, []string{"13123", "05109", "05109"}, "", "9990", "5000", "4990", "1000", "2990"))
	if z.Name != "Mixta" || len(z.Areas) != 2 {
		t.Fatalf("zona %+v", z)
	}
	ctx, sc := e.ctx()
	got, _ := e.svc.Get(ctx, sc, z.ID)
	if len(got.Rates) != 3 || *got.Rates[0].MaxWeightGrams != 1000 || *got.Rates[1].MaxWeightGrams != 5000 || got.Rates[2].MaxWeightGrams != nil {
		t.Fatalf("tarifas %+v", got.Rates)
	}
	if got.Rates[2].Price != 9990 {
		t.Fatalf("precio del sin límite %d", got.Rates[2].Price)
	}
}

func TestNombreDuplicado(t *testing.T) {
	e := newEnv(t)
	e.create(t, input("Santiago", []string{"RM"}, nil, "", "1"))
	ctx, sc := e.ctx()
	_, err := e.svc.Create(ctx, sc, input("Santiago", []string{"VS"}, nil, "", "1"))
	if fieldsOf(t, err)["name"] != "Ya existe una zona con ese nombre." {
		t.Fatalf("campos %v", fieldsOf(t, err))
	}
}

func TestEditarZonaReemplazaAreasYTarifas(t *testing.T) {
	e := newEnv(t)
	z := e.create(t, input("Sur", []string{"RM"}, nil, "1000", "100"))
	ctx, sc := e.ctx()
	// Se puede conservar las propias áreas al editar.
	up, err := e.svc.Update(ctx, sc, z.ID, input("Sur 2", []string{"RM"}, []string{}, "2000", "250", "", "900"))
	if err != nil {
		t.Fatal(err)
	}
	got, _ := e.svc.Get(ctx, sc, z.ID)
	if up.Name != "Sur 2" || got.Name != "Sur 2" || len(got.Rates) != 2 || got.Rates[1].MaxWeightGrams != nil {
		t.Fatalf("zona %+v", got)
	}
	other := e.create(t, input("Otra", []string{"VS"}, nil, "", "1"))
	if _, err := e.svc.Update(ctx, sc, other.ID, input("Otra", []string{"RM"}, nil, "", "1")); fieldsOf(t, err)["areas"] == "" {
		t.Fatal("editar a un área ocupada debe fallar")
	}
	if _, err := e.svc.Update(ctx, sc, "no-existe", input("X", []string{"RM"}, nil, "", "1")); !errors.Is(err, shipping.ErrNotFound) {
		t.Fatalf("zona inexistente: %v", err)
	}
}

// Escenario «Eliminar una zona».
func TestEliminarZona(t *testing.T) {
	e := newEnv(t)
	a := e.create(t, input("A", []string{"RM"}, nil, "", "1"))
	e.create(t, input("B", []string{"VS"}, nil, "", "1"))
	ctx, sc := e.ctx()
	if err := e.svc.Delete(ctx, sc, a.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.Get(ctx, sc, a.ID); !errors.Is(err, shipping.ErrNotFound) {
		t.Fatalf("la zona sigue: %v", err)
	}
	if z, _ := e.svc.ResolveZone(ctx, e.orgID, "RM", "13101"); z != nil {
		t.Fatal("la zona eliminada sigue resolviendo")
	}
	if err := e.svc.Delete(ctx, sc, a.ID); !errors.Is(err, shipping.ErrNotFound) {
		t.Fatalf("segundo borrado: %v", err)
	}
	// Los hijos se van con la zona.
	var n int
	if err := e.db.QueryRow(`SELECT (SELECT count(*) FROM shipping_zone_areas WHERE zone_id = $1) + (SELECT count(*) FROM shipping_zone_rates WHERE zone_id = $1)`, a.ID).Scan(&n); err != nil || n != 0 {
		t.Fatalf("hijos huérfanos %d %v", n, err)
	}
}

// Escenario «Tienda existente».
func TestTiendaExistenteEmpiezaConCostoFijo(t *testing.T) {
	e := newEnv(t)
	ctx, sc := e.ctx()
	st, err := e.stores.Ensure(ctx, sc)
	if err != nil || st.ShippingMode != store.ShippingModeFlat {
		t.Fatalf("modo %q %v", st.ShippingMode, err)
	}
}

// Escenario «Activar sin zonas».
func TestActivarZonasSinZonas(t *testing.T) {
	e := newEnv(t)
	ctx, sc := e.ctx()
	if err := e.svc.SetMode(ctx, sc, store.ShippingModeZones); !errors.Is(err, shipping.ErrNoZones) {
		t.Fatalf("error %v", err)
	}
	st, _ := e.stores.Ensure(ctx, sc)
	if st.ShippingMode != store.ShippingModeFlat {
		t.Fatalf("el modo cambió a %q", st.ShippingMode)
	}
}

func TestCambiarDeModoYRepetirNoAudita(t *testing.T) {
	e := newEnv(t)
	e.create(t, input("A", []string{"RM"}, nil, "", "1"))
	ctx, sc := e.ctx()
	if err := e.svc.SetMode(ctx, sc, store.ShippingModeZones); err != nil {
		t.Fatal(err)
	}
	if err := e.svc.SetMode(ctx, sc, store.ShippingModeZones); err != nil {
		t.Fatal(err)
	}
	st, _ := e.stores.Ensure(ctx, sc)
	if st.ShippingMode != store.ShippingModeZones {
		t.Fatalf("modo %q", st.ShippingMode)
	}
	if err := e.svc.SetMode(ctx, sc, "otro"); fieldsOf(t, err)["mode"] == "" {
		t.Fatal("un modo inválido debe fallar")
	}
	changed := 0
	for _, a := range e.auditActions(t) {
		if a == "shipping.mode_changed" {
			changed++
		}
	}
	if changed != 1 {
		t.Fatalf("shipping.mode_changed registrado %d veces", changed)
	}
}

// Escenario «Eliminar la última zona».
func TestEliminarLaUltimaZonaConModoPorZonas(t *testing.T) {
	e := newEnv(t)
	z := e.create(t, input("Única", []string{"RM"}, nil, "", "1"))
	ctx, sc := e.ctx()
	if err := e.svc.SetMode(ctx, sc, store.ShippingModeZones); err != nil {
		t.Fatal(err)
	}
	if err := e.svc.Delete(ctx, sc, z.ID); !errors.Is(err, shipping.ErrLastZone) {
		t.Fatalf("error %v", err)
	}
	if _, err := e.svc.Get(ctx, sc, z.ID); err != nil {
		t.Fatal("la zona se borró igual")
	}
	// Con costo fijo sí se puede.
	if err := e.svc.SetMode(ctx, sc, store.ShippingModeFlat); err != nil {
		t.Fatal(err)
	}
	if err := e.svc.Delete(ctx, sc, z.ID); err != nil {
		t.Fatal(err)
	}
}

// Escenario «Auditoría».
func TestAuditoria(t *testing.T) {
	e := newEnv(t)
	z := e.create(t, input("Santiago", []string{"RM"}, nil, "", "1"))
	ctx, sc := e.ctx()
	if _, err := e.svc.Update(ctx, sc, z.ID, input("Santiago", []string{"RM"}, nil, "", "2")); err != nil {
		t.Fatal(err)
	}
	e.create(t, input("Otra", []string{"VS"}, nil, "", "1"))
	if err := e.svc.Delete(ctx, sc, z.ID); err != nil {
		t.Fatal(err)
	}
	got := e.auditActions(t)
	for _, want := range []string{"shipping.zone_created", "shipping.zone_updated", "shipping.zone_deleted"} {
		if !slices.Contains(got, want) {
			t.Errorf("falta %s (hay %v)", want, got)
		}
	}
	var entity, id, name string
	if err := e.db.QueryRow(`SELECT entity_type, entity_id, metadata->>'name' FROM audit_log
		WHERE org_id = $1 AND action = 'shipping.zone_created' ORDER BY occurred_at LIMIT 1`, e.orgID).Scan(&entity, &id, &name); err != nil {
		t.Fatal(err)
	}
	if entity != "shipping_zone" || id != z.ID || name != "Santiago" {
		t.Fatalf("fila %s %s %s", entity, id, name)
	}
}

// Escenario «Sin permiso».
func TestSinPermisoNoHaceNada(t *testing.T) {
	e := newEnv(t)
	z := e.create(t, input("A", []string{"RM"}, nil, "", "1"))
	ctx, sc := e.ctxWithRole(orgctx.RoleMember)
	if _, err := e.svc.List(ctx, sc); !errors.Is(err, shipping.ErrForbidden) {
		t.Fatalf("List: %v", err)
	}
	if _, err := e.svc.Get(ctx, sc, z.ID); !errors.Is(err, shipping.ErrForbidden) {
		t.Fatalf("Get: %v", err)
	}
	if _, err := e.svc.Create(ctx, sc, input("B", []string{"VS"}, nil, "", "1")); !errors.Is(err, shipping.ErrForbidden) {
		t.Fatalf("Create: %v", err)
	}
	if _, err := e.svc.Update(ctx, sc, z.ID, input("B", []string{"VS"}, nil, "", "1")); !errors.Is(err, shipping.ErrForbidden) {
		t.Fatalf("Update: %v", err)
	}
	if err := e.svc.Delete(ctx, sc, z.ID); !errors.Is(err, shipping.ErrForbidden) {
		t.Fatalf("Delete: %v", err)
	}
	if err := e.svc.SetMode(ctx, sc, store.ShippingModeZones); !errors.Is(err, shipping.ErrForbidden) {
		t.Fatalf("SetMode: %v", err)
	}
	if err := e.svc.SetMode(ctx, scopeWithout(sc), store.ShippingModeFlat); !errors.Is(err, shipping.ErrForbidden) {
		t.Fatalf("sin usuario: %v", err)
	}
}

func TestLimiteDeZonas(t *testing.T) {
	e := newEnv(t)
	// Inserta 100 zonas directo para no crear 100 áreas válidas por el servicio.
	for i := 0; i < shipping.MaxZones; i++ {
		if _, err := e.db.Exec(`INSERT INTO shipping_zones (id, org_id, name, created_at, updated_at) VALUES (gen_random_uuid(), $1, $2, now(), now())`,
			e.orgID, "Zona "+strings.Repeat("x", 1)+string(rune('a'+i/26))+string(rune('a'+i%26))); err != nil {
			t.Fatal(err)
		}
	}
	ctx, sc := e.ctx()
	_, err := e.svc.Create(ctx, sc, input("Una más", []string{"RM"}, nil, "", "1"))
	if fieldsOf(t, err)["name"] != "Puedes crear hasta 100 zonas." {
		t.Fatalf("campos %v", fieldsOf(t, err))
	}
}
