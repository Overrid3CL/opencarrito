package coupon_test

import (
	"errors"
	"testing"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/feature/coupon"
)

func fieldsOf(t *testing.T, err error) map[string]string {
	t.Helper()
	var ve *coupon.ValidationError
	if !errors.As(err, &ve) {
		t.Fatalf("se esperaba ValidationError, hubo %v", err)
	}
	return ve.Fields
}

func TestCrearUnCuponPorcentual(t *testing.T) {
	e := newEnv(t)
	c := e.create(t, percentInput("verano10", 10))
	if c.Code != "VERANO10" || c.Kind != coupon.KindPercent || c.Value != 10 || !c.Enabled || c.MinSubtotal != 0 || c.MaxUses != nil {
		t.Fatalf("cupón %+v", c)
	}
	ctx, _ := e.ctx()
	got, err := e.svc.FindByCode(ctx, e.orgID, "VERANO10")
	if err != nil || got.ID != c.ID {
		t.Fatalf("FindByCode %+v %v", got, err)
	}
}

func TestCodigoRepetido(t *testing.T) {
	e := newEnv(t)
	e.create(t, percentInput("VERANO10", 10))
	ctx, sc := e.ctx()
	_, err := e.svc.Create(ctx, sc, percentInput(" verano10 ", 20))
	if got := fieldsOf(t, err)["code"]; got != "Ya existe un cupón con ese código" {
		t.Fatalf("mensaje %q", got)
	}
	items, err := e.svc.List(ctx, e.orgID)
	if err != nil || len(items) != 1 || items[0].Coupon.Value != 10 {
		t.Fatalf("lista %+v %v", items, err)
	}
}

func TestValidacionDeCampos(t *testing.T) {
	past := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	later := past.Add(24 * time.Hour)
	zero, big := 0, 3_000_000_000
	cases := []struct {
		name  string
		in    coupon.Input
		field string
	}{
		{"porcentaje 0", percentInput("OK1", 0), "value"},
		{"porcentaje 101", percentInput("OK1", 101), "value"},
		{"monto 0", coupon.Input{Code: "OK1", Kind: coupon.KindFixed, Value: 0}, "value"},
		{"monto sobre el máximo", coupon.Input{Code: "OK1", Kind: coupon.KindFixed, Value: coupon.MaxValue + 1}, "value"},
		{"tipo desconocido", coupon.Input{Code: "OK1", Kind: "bogo", Value: 1}, "kind"},
		{"código con caracteres no permitidos", percentInput("10% off", 10), "code"},
		{"código corto", percentInput("AB", 10), "code"},
		{"código largo", percentInput("ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789-_ABCD", 10), "code"},
		{"código vacío", percentInput("   ", 10), "code"},
		{"compra mínima negativa", coupon.Input{Code: "OK1", Kind: coupon.KindPercent, Value: 5, MinSubtotal: -1}, "min_subtotal"},
		{"tope en cero", coupon.Input{Code: "OK1", Kind: coupon.KindPercent, Value: 5, MaxUses: &zero}, "max_uses"},
		{"tope sobre INTEGER", coupon.Input{Code: "OK1", Kind: coupon.KindPercent, Value: 5, MaxUses: &big}, "max_uses"},
		{"fechas invertidas", coupon.Input{Code: "OK1", Kind: coupon.KindPercent, Value: 5, StartsAt: &later, EndsAt: &past}, "ends_at"},
		{"fechas iguales", coupon.Input{Code: "OK1", Kind: coupon.KindPercent, Value: 5, StartsAt: &past, EndsAt: &past}, "ends_at"},
	}
	e := newEnv(t)
	ctx, sc := e.ctx()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := e.svc.Create(ctx, sc, tc.in)
			if fieldsOf(t, err)[tc.field] == "" {
				t.Fatalf("no marcó %q: %v", tc.field, err)
			}
		})
	}
	items, err := e.svc.List(ctx, e.orgID)
	if err != nil || len(items) != 0 {
		t.Fatalf("no debía guardarse nada: %+v %v", items, err)
	}
}

func TestMontoFijoEnLosLimites(t *testing.T) {
	e := newEnv(t)
	e.create(t, coupon.Input{Code: "MIN", Kind: coupon.KindFixed, Value: 1})
	e.create(t, coupon.Input{Code: "MAX", Kind: coupon.KindFixed, Value: coupon.MaxValue, MinSubtotal: coupon.MaxValue})
	e.create(t, percentInput("CIEN", 100))
}

func TestElCodigoNoSePuedeCambiar(t *testing.T) {
	e := newEnv(t)
	c := e.create(t, percentInput("VERANO10", 10))
	ctx, sc := e.ctx()
	in := coupon.Input{Code: "OTRO", Kind: coupon.KindFixed, Value: 5000, MinSubtotal: 20000}
	got, err := e.svc.Update(ctx, sc, c.ID, in)
	if err != nil {
		t.Fatal(err)
	}
	if got.Code != "VERANO10" || got.Kind != coupon.KindFixed || got.Value != 5000 || got.MinSubtotal != 20000 {
		t.Fatalf("cupón %+v", got)
	}
	read, err := e.svc.Get(ctx, e.orgID, c.ID)
	if err != nil || read.Code != "VERANO10" || read.Value != 5000 {
		t.Fatalf("leído %+v %v", read, err)
	}
}

func TestNoHayBorrado(t *testing.T) {
	// Un cupón con pedidos no se puede borrar: solo se deshabilita. El servicio ni siquiera ofrece borrar.
	e := newEnv(t)
	c := e.create(t, percentInput("VERANO10", 10))
	e.seedUse(t, c.ID, true, "paid", time.Now().Add(time.Hour))
	if _, err := e.db.Exec(`DELETE FROM coupons WHERE id = $1`, c.ID); err == nil {
		t.Fatal("la base permitió borrar un cupón con pedidos")
	}
}

func TestAuditoria(t *testing.T) {
	e := newEnv(t)
	ctx, sc := e.ctx()
	c, err := e.svc.Create(ctx, sc, percentInput("VERANO10", 10))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.Update(ctx, sc, c.ID, percentInput("", 15)); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.SetEnabled(ctx, sc, c.ID, false); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.SetEnabled(ctx, sc, c.ID, true); err != nil {
		t.Fatal(err)
	}
	rows, err := e.db.Query(`SELECT action, entity_type, entity_id, actor_id, actor_label, metadata->>'code'
		FROM audit_log WHERE org_id = $1 ORDER BY occurred_at, id`, e.orgID)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	got := map[string]bool{}
	for rows.Next() {
		var action, entity, id, actor, label, code string
		if err := rows.Scan(&action, &entity, &id, &actor, &label, &code); err != nil {
			t.Fatal(err)
		}
		if entity != "coupon" || id != c.ID || actor != e.userID || label != "ana@example.com" || code != "VERANO10" {
			t.Fatalf("fila %s %s %s %s %s %s", action, entity, id, actor, label, code)
		}
		got[action] = true
	}
	for _, want := range []string{"coupon.created", "coupon.updated", "coupon.enabled", "coupon.disabled"} {
		if !got[want] {
			t.Errorf("falta %s en la auditoría (hay %v)", want, got)
		}
	}
}

func TestAuditoriaEsAtomicaConElCambio(t *testing.T) {
	// Si la auditoría falla, el cambio se deshace: se registra con RecordTx en la misma transacción.
	e := newEnv(t)
	ctx, sc := e.ctx()
	c := e.create(t, percentInput("VERANO10", 10))
	if _, err := e.db.Exec(`ALTER TABLE audit_log ADD CONSTRAINT test_no_coupon_audit CHECK (action NOT LIKE 'coupon.%') NOT VALID`); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = e.db.Exec(`ALTER TABLE audit_log DROP CONSTRAINT IF EXISTS test_no_coupon_audit`) })
	if _, err := e.svc.SetEnabled(ctx, sc, c.ID, false); err == nil {
		t.Fatal("se esperaba un error de auditoría")
	}
	got, err := e.svc.Get(ctx, e.orgID, c.ID)
	if err != nil || !got.Enabled {
		t.Fatalf("el cambio no se deshizo: %+v %v", got, err)
	}
	if _, err := e.svc.Create(ctx, sc, percentInput("OTRO10", 10)); err == nil {
		t.Fatal("se esperaba un error de auditoría al crear")
	}
	if _, err := e.svc.FindByCode(ctx, e.orgID, "OTRO10"); !errors.Is(err, coupon.ErrNotFound) {
		t.Fatalf("el alta no se deshizo: %v", err)
	}
}

func TestEstadoYUsosEnLaLista(t *testing.T) {
	e := newEnv(t)
	ctx, sc := e.ctx()
	hour := time.Hour
	now := time.Now()
	future := now.Add(24 * hour)
	past := now.Add(-hour)
	one, hundred := 1, 100

	activo := e.create(t, coupon.Input{Code: "ACTIVO", Kind: coupon.KindPercent, Value: 10, MaxUses: &hundred})
	agotado := e.create(t, coupon.Input{Code: "AGOTADO", Kind: coupon.KindPercent, Value: 10, MaxUses: &one})
	e.create(t, coupon.Input{Code: "PROGRAMADO", Kind: coupon.KindPercent, Value: 10, StartsAt: &future})
	e.create(t, coupon.Input{Code: "VENCIDO", Kind: coupon.KindPercent, Value: 10, EndsAt: &past})
	apagado := e.create(t, coupon.Input{Code: "APAGADO", Kind: coupon.KindPercent, Value: 10})
	if _, err := e.svc.SetEnabled(ctx, sc, apagado.ID, false); err != nil {
		t.Fatal(err)
	}

	for i := 0; i < 3; i++ {
		e.seedUse(t, activo.ID, true, "paid", now.Add(-hour))
	}
	e.seedUse(t, activo.ID, true, "pending_payment", now.Add(hour))  // pendiente vigente: cuenta
	e.seedUse(t, activo.ID, true, "pending_payment", now.Add(-hour)) // pendiente vencido: no
	e.seedUse(t, activo.ID, true, "expired", now.Add(-hour))
	e.seedUse(t, activo.ID, true, "cancelled", now.Add(hour))
	e.seedUse(t, activo.ID, false, "paid", now) // prueba: aparte
	e.seedUse(t, agotado.ID, true, "paid", now)

	items, err := e.svc.List(ctx, e.orgID)
	if err != nil {
		t.Fatal(err)
	}
	byCode := map[string]coupon.Item{}
	for _, it := range items {
		byCode[it.Coupon.Code] = it
	}
	cases := []struct {
		code   string
		status string
		live   int
		test   int
	}{
		{"ACTIVO", coupon.StatusActive, 4, 1},
		{"AGOTADO", coupon.StatusExhausted, 1, 0},
		{"PROGRAMADO", coupon.StatusScheduled, 0, 0},
		{"VENCIDO", coupon.StatusExpired, 0, 0},
		{"APAGADO", coupon.StatusDisabled, 0, 0},
	}
	for _, tc := range cases {
		got := byCode[tc.code]
		if got.Status != tc.status || got.Usage.Live != tc.live || got.Usage.Test != tc.test {
			t.Errorf("%s: estado %q usos %+v, quería %q %d/%d", tc.code, got.Status, got.Usage, tc.status, tc.live, tc.test)
		}
	}
}

func TestUsosDeCuponesSinPedidosSonCero(t *testing.T) {
	e := newEnv(t)
	e.create(t, percentInput("VERANO10", 10))
	ctx, _ := e.ctx()
	items, err := e.svc.List(ctx, e.orgID)
	if err != nil || len(items) != 1 || items[0].Usage.Live != 0 || items[0].Status != coupon.StatusActive {
		t.Fatalf("%+v %v", items, err)
	}
}

func TestAvailable(t *testing.T) {
	now := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	before, after := now.Add(-time.Hour), now.Add(time.Hour)
	one := 1
	cases := []struct {
		name string
		c    coupon.Coupon
		uses int
		want bool
	}{
		{"habilitado sin límites", coupon.Coupon{Enabled: true}, 99, true},
		{"deshabilitado", coupon.Coupon{}, 0, false},
		{"aún no empieza", coupon.Coupon{Enabled: true, StartsAt: &after}, 0, false},
		{"empieza justo ahora", coupon.Coupon{Enabled: true, StartsAt: &now}, 0, true},
		{"ya empezó", coupon.Coupon{Enabled: true, StartsAt: &before}, 0, true},
		{"termina justo ahora", coupon.Coupon{Enabled: true, EndsAt: &now}, 0, false},
		{"termina después", coupon.Coupon{Enabled: true, EndsAt: &after}, 0, true},
		{"con tope y usos bajo el tope", coupon.Coupon{Enabled: true, MaxUses: &one}, 0, true},
		{"con tope agotado", coupon.Coupon{Enabled: true, MaxUses: &one}, 1, false},
	}
	for _, tc := range cases {
		if got := tc.c.Available(now, tc.uses); got != tc.want {
			t.Errorf("%s: %v, quería %v", tc.name, got, tc.want)
		}
	}
}

func TestNormalizeCode(t *testing.T) {
	cases := []struct {
		in   string
		want string
		ok   bool
	}{
		{" verano10 ", "VERANO10", true},
		{"a_b-c", "A_B-C", true},
		{"AB", "AB", false},
		{"10% off", "10% OFF", false},
		{"ñandú", "ÑANDÚ", false},
		{"", "", false},
	}
	for _, tc := range cases {
		got, ok := coupon.NormalizeCode(tc.in)
		if got != tc.want || ok != tc.ok {
			t.Errorf("NormalizeCode(%q) = %q, %v", tc.in, got, ok)
		}
	}
}
