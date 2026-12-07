package store_test

import (
	"errors"
	"regexp"
	"strings"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/feature/store"
	"github.com/Overrid3CL/opencarrito/internal/platform/audit"
)

func TestUnaTiendaPorOrganizacion_PrimeraVisita(t *testing.T) {
	db := setupDB(t)
	orgID, userID := seedNamedOrg(t, db, "Poleras Ñuñoa")
	svc := newService(db)
	ctx := ownerCtx(orgID, userID)

	st, err := svc.Ensure(ctx, ownerScope(orgID, userID))
	if err != nil {
		t.Fatal(err)
	}
	if st.PublicName != "Poleras Ñuñoa" || st.Currency != "CLP" || !st.DeliveryEnabled || st.ShippingFlatCost != 0 || st.PickupEnabled {
		t.Fatalf("tienda por defecto = %+v", st)
	}
	testKey, liveKey, err := svc.ActiveKeys(ctx, orgID)
	if err != nil {
		t.Fatal(err)
	}
	if !regexp.MustCompile(`^pk_test_[A-Za-z0-9]{24}$`).MatchString(testKey) {
		t.Fatalf("clave de prueba %q", testKey)
	}
	if !regexp.MustCompile(`^pk_live_[A-Za-z0-9]{24}$`).MatchString(liveKey) {
		t.Fatalf("clave real %q", liveKey)
	}
}

func TestUnaTiendaPorOrganizacion_SegundaVisita(t *testing.T) {
	db := setupDB(t)
	orgID, userID := seedNamedOrg(t, db, "Poleras Ñuñoa")
	svc := newService(db)
	ctx := ownerCtx(orgID, userID)
	sc := ownerScope(orgID, userID)

	if _, err := svc.Ensure(ctx, sc); err != nil {
		t.Fatal(err)
	}
	test1, live1, err := svc.ActiveKeys(ctx, orgID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Ensure(ctx, sc); err != nil {
		t.Fatal(err)
	}
	test2, live2, err := svc.ActiveKeys(ctx, orgID)
	if err != nil {
		t.Fatal(err)
	}
	if test1 != test2 || live1 != live2 {
		t.Fatalf("la segunda visita rotó claves: test %s→%s live %s→%s", test1, test2, live1, live2)
	}
	var stores int
	if err := db.QueryRow(`SELECT COUNT(*) FROM stores WHERE org_id = $1`, orgID).Scan(&stores); err != nil {
		t.Fatal(err)
	}
	if stores != 1 {
		t.Fatalf("stores = %d, quiero 1", stores)
	}
	var keys int
	if err := db.QueryRow(`SELECT COUNT(*) FROM store_publishable_keys WHERE org_id = $1`, orgID).Scan(&keys); err != nil {
		t.Fatal(err)
	}
	if keys != 2 {
		t.Fatalf("claves = %d, quiero 2", keys)
	}
}

func TestDatosYMetodosDeEntrega_GuardarUnaConfiguracionValida(t *testing.T) {
	db := setupDB(t)
	orgID, userID := seedNamedOrg(t, db, "Otra")
	svc := newService(db)
	ctx := ownerCtx(orgID, userID)
	sc := ownerScope(orgID, userID)
	if _, err := svc.Ensure(ctx, sc); err != nil {
		t.Fatal(err)
	}
	st, err := svc.Update(ctx, sc, store.UpdateInput{
		PublicName:         "Poleras Ñuñoa",
		NotificationEmail:  "ventas@polerasnunoa.cl",
		DeliveryEnabled:    true,
		ShippingFlatCost:   "3990",
		PickupEnabled:      true,
		PickupInstructions: "Lunes a viernes de 10 a 18",
	})
	if err != nil {
		t.Fatal(err)
	}
	if st.PublicName != "Poleras Ñuñoa" || st.NotificationEmail != "ventas@polerasnunoa.cl" ||
		!st.DeliveryEnabled || st.ShippingFlatCost != 3990 || !st.PickupEnabled ||
		st.PickupInstructions != "Lunes a viernes de 10 a 18" || st.Currency != "CLP" {
		t.Fatalf("guardado = %+v", st)
	}
}

func TestDatosYMetodosDeEntrega_CostoDeEnvioConFormatoInvalido(t *testing.T) {
	for _, cost := range []string{"3.990", "-1"} {
		t.Run(cost, func(t *testing.T) {
			db := setupDB(t)
			orgID, userID := seedNamedOrg(t, db, "Poleras Ñuñoa")
			svc := newService(db)
			ctx := ownerCtx(orgID, userID)
			sc := ownerScope(orgID, userID)
			if _, err := svc.Ensure(ctx, sc); err != nil {
				t.Fatal(err)
			}
			_, err := svc.Update(ctx, sc, store.UpdateInput{
				PublicName: "Poleras Ñuñoa", DeliveryEnabled: true, ShippingFlatCost: cost,
			})
			fields := store.FieldErrors(err)
			if fields["shipping_flat_cost"] == "" {
				t.Fatalf("costo %q: err=%v fields=%v", cost, err, fields)
			}
			got, err := svc.Get(ctx, orgID)
			if err != nil {
				t.Fatal(err)
			}
			if got.PublicName != "Poleras Ñuñoa" || got.ShippingFlatCost != 0 || !got.DeliveryEnabled || got.PickupEnabled {
				t.Fatalf("se guardó un costo inválido: %+v", got)
			}
		})
	}
}

func TestDatosYMetodosDeEntrega_NingunMetodoDeEntrega(t *testing.T) {
	db := setupDB(t)
	orgID, userID := seedNamedOrg(t, db, "Poleras Ñuñoa")
	svc := newService(db)
	ctx := ownerCtx(orgID, userID)
	sc := ownerScope(orgID, userID)
	if _, err := svc.Ensure(ctx, sc); err != nil {
		t.Fatal(err)
	}
	_, err := svc.Update(ctx, sc, store.UpdateInput{
		PublicName: "Poleras Ñuñoa", ShippingFlatCost: "0",
	})
	fields := store.FieldErrors(err)
	if !strings.Contains(fields["delivery_enabled"], "al menos un método") {
		t.Fatalf("fields=%v err=%v", fields, err)
	}
	got, err := svc.Get(ctx, orgID)
	if err != nil {
		t.Fatal(err)
	}
	if !got.DeliveryEnabled || got.PickupEnabled {
		t.Fatalf("se guardó sin métodos: %+v", got)
	}
}

func TestDatosYMetodosDeEntrega_CorreoInvalido(t *testing.T) {
	db := setupDB(t)
	orgID, userID := seedNamedOrg(t, db, "Poleras Ñuñoa")
	svc := newService(db)
	ctx := ownerCtx(orgID, userID)
	sc := ownerScope(orgID, userID)
	if _, err := svc.Ensure(ctx, sc); err != nil {
		t.Fatal(err)
	}
	_, err := svc.Update(ctx, sc, store.UpdateInput{
		PublicName: "Poleras Ñuñoa", NotificationEmail: "ventas@", DeliveryEnabled: true, ShippingFlatCost: "0",
	})
	if store.FieldErrors(err)["notification_email"] == "" {
		t.Fatalf("err=%v", err)
	}
	got, err := svc.Get(ctx, orgID)
	if err != nil {
		t.Fatal(err)
	}
	if got.NotificationEmail != "" {
		t.Fatalf("se guardó el correo inválido: %q", got.NotificationEmail)
	}
}

func TestDominiosPermitidos_Normalizacion(t *testing.T) {
	db := setupDB(t)
	orgID, userID := seedNamedOrg(t, db, "Poleras Ñuñoa")
	svc := newService(db)
	ctx := ownerCtx(orgID, userID)
	sc := ownerScope(orgID, userID)
	if _, err := svc.Ensure(ctx, sc); err != nil {
		t.Fatal(err)
	}
	d, err := svc.AddDomain(ctx, sc, "https://WWW.PolerasNunoa.cl:443/tienda")
	if err != nil {
		t.Fatal(err)
	}
	if d.Host != "polerasnunoa.cl" {
		t.Fatalf("host = %q", d.Host)
	}
	list, err := svc.ListDomains(ctx, sc)
	if err != nil || len(list) != 1 || list[0].Host != "polerasnunoa.cl" {
		t.Fatalf("lista = %+v err=%v", list, err)
	}
}

func TestDominiosPermitidos_DominioRepetido(t *testing.T) {
	db := setupDB(t)
	orgID, userID := seedNamedOrg(t, db, "Poleras Ñuñoa")
	svc := newService(db)
	ctx := ownerCtx(orgID, userID)
	sc := ownerScope(orgID, userID)
	if _, err := svc.Ensure(ctx, sc); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.AddDomain(ctx, sc, "polerasnunoa.cl"); err != nil {
		t.Fatal(err)
	}
	_, err := svc.AddDomain(ctx, sc, "www.polerasnunoa.cl")
	if !errors.Is(err, store.ErrDomainExists) {
		t.Fatalf("err=%v", err)
	}
	list, err := svc.ListDomains(ctx, sc)
	if err != nil || len(list) != 1 {
		t.Fatalf("lista = %+v err=%v", list, err)
	}
}

func TestDominiosPermitidos_EntradaQueNoEsUnDominio(t *testing.T) {
	db := setupDB(t)
	orgID, userID := seedNamedOrg(t, db, "Poleras Ñuñoa")
	svc := newService(db)
	ctx := ownerCtx(orgID, userID)
	sc := ownerScope(orgID, userID)
	if _, err := svc.Ensure(ctx, sc); err != nil {
		t.Fatal(err)
	}
	for _, raw := range []string{"no es un dominio", "http://", ""} {
		_, err := svc.AddDomain(ctx, sc, raw)
		if !errors.Is(err, store.ErrInvalidHost) {
			t.Fatalf("%q: err=%v", raw, err)
		}
	}
	list, err := svc.ListDomains(ctx, sc)
	if err != nil || len(list) != 0 {
		t.Fatalf("lista = %+v err=%v", list, err)
	}
}

func TestDominiosPermitidos_Eliminar(t *testing.T) {
	db := setupDB(t)
	orgID, userID := seedNamedOrg(t, db, "Poleras Ñuñoa")
	svc := newService(db)
	ctx := ownerCtx(orgID, userID)
	sc := ownerScope(orgID, userID)
	if _, err := svc.Ensure(ctx, sc); err != nil {
		t.Fatal(err)
	}
	d, err := svc.AddDomain(ctx, sc, "polerasnunoa.cl")
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.RemoveDomain(ctx, sc, d.ID); err != nil {
		t.Fatal(err)
	}
	list, err := svc.ListDomains(ctx, sc)
	if err != nil || len(list) != 0 {
		t.Fatalf("lista = %+v err=%v", list, err)
	}
	allowed, err := svc.HostAllowed(ctx, orgID, "polerasnunoa.cl", true)
	if err != nil || allowed {
		t.Fatalf("allowed=%v err=%v", allowed, err)
	}
}

func TestUnaClaveActivaPorModo_RotarUnaClave(t *testing.T) {
	db := setupDB(t)
	orgID, userID := seedNamedOrg(t, db, "Poleras Ñuñoa")
	svc := store.NewService(store.NewPostgresRepository(db))
	svc.SetAudit(audit.NewRecorder(db))
	ctx := ownerCtx(orgID, userID)
	sc := ownerScope(orgID, userID)
	if _, err := svc.Ensure(ctx, sc); err != nil {
		t.Fatal(err)
	}
	oldTest, oldLive, err := svc.ActiveKeys(ctx, orgID)
	if err != nil {
		t.Fatal(err)
	}
	newTest, err := svc.RotateKey(ctx, sc, false)
	if err != nil {
		t.Fatal(err)
	}
	if newTest == oldTest || newTest == "" {
		t.Fatalf("clave nueva = %q, anterior = %q", newTest, oldTest)
	}
	gotTest, gotLive, err := svc.ActiveKeys(ctx, orgID)
	if err != nil {
		t.Fatal(err)
	}
	if gotTest != newTest || gotLive != oldLive {
		t.Fatalf("test=%q live=%q, quiero test=%q live=%q", gotTest, gotLive, newTest, oldLive)
	}
	if _, err := svc.ResolveKey(ctx, oldTest); !errors.Is(err, store.ErrInvalidKey) {
		t.Fatalf("la clave anterior sigue válida: %v", err)
	}
	info, err := svc.ResolveKey(ctx, newTest)
	if err != nil || info.OrgID != orgID || info.Livemode {
		t.Fatalf("clave nueva: %+v err=%v", info, err)
	}
	var meta string
	if err := db.QueryRow(`SELECT metadata::text FROM audit_log WHERE org_id = $1 AND action = 'store.key_rotated'`, orgID).Scan(&meta); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(meta, newTest) || strings.Contains(meta, oldTest) {
		t.Fatalf("la auditoría guardó la clave: %s", meta)
	}
}

func TestResolveKey_ClaveDesconocidaMalFormadaORotada(t *testing.T) {
	db := setupDB(t)
	orgID, userID := seedNamedOrg(t, db, "Poleras Ñuñoa")
	svc := newService(db)
	ctx := ownerCtx(orgID, userID)
	if _, err := svc.Ensure(ctx, ownerScope(orgID, userID)); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"pk_test_noexiste", "sk_algo"} {
		if _, err := svc.ResolveKey(ctx, key); !errors.Is(err, store.ErrInvalidKey) {
			t.Fatalf("%q: %v", key, err)
		}
	}
}

func TestHostAllowed_LocalhostSoloEnPrueba(t *testing.T) {
	db := setupDB(t)
	orgID, userID := seedNamedOrg(t, db, "Poleras Ñuñoa")
	svc := newService(db)
	ctx := ownerCtx(orgID, userID)
	ok, err := svc.HostAllowed(ctx, orgID, "localhost", false)
	if err != nil || !ok {
		t.Fatalf("prueba localhost: ok=%v err=%v", ok, err)
	}
	ok, err = svc.HostAllowed(ctx, orgID, "127.0.0.1", false)
	if err != nil || !ok {
		t.Fatalf("prueba 127.0.0.1: ok=%v err=%v", ok, err)
	}
	ok, err = svc.HostAllowed(ctx, orgID, "localhost", true)
	if err != nil || ok {
		t.Fatalf("real localhost: ok=%v err=%v", ok, err)
	}
}
