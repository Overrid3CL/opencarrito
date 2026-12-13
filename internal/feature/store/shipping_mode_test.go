package store_test

import (
	"context"
	"errors"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/feature/store"
	"github.com/google/uuid"
)

// Escenario «Tienda existente»: nace con costo fijo y editar la tienda no toca el modo.
func TestModoDeDespacho_PorDefectoCostoFijo(t *testing.T) {
	db := setupDB(t)
	orgID, userID := seedNamedOrg(t, db, "Poleras")
	svc := newService(db)
	ctx := ownerCtx(orgID, userID)
	st, err := svc.Ensure(ctx, ownerScope(orgID, userID))
	if err != nil || st.ShippingMode != store.ShippingModeFlat {
		t.Fatalf("modo %q %v", st.ShippingMode, err)
	}
	if _, err := db.Exec(`UPDATE stores SET shipping_mode = 'zones' WHERE org_id = $1`, orgID); err != nil {
		t.Fatal(err)
	}
	got, err := svc.Update(ctx, ownerScope(orgID, userID), store.UpdateInput{
		PublicName: "Poleras", DeliveryEnabled: true, ShippingFlatCost: "3990",
	})
	if err != nil || got.ShippingMode != store.ShippingModeZones || got.ShippingFlatCost != 3990 {
		t.Fatalf("guardar la tienda cambió el modo o el costo: %+v %v", got, err)
	}
}

func TestModoDeDespacho_BloquearYCambiarEnUnaTransaccion(t *testing.T) {
	db := setupDB(t)
	orgID, userID := seedNamedOrg(t, db, "Poleras")
	svc := newService(db)
	if _, err := svc.Ensure(ownerCtx(orgID, userID), ownerScope(orgID, userID)); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	mode, err := svc.LockShippingMode(ctx, tx, orgID)
	if err != nil || mode != store.ShippingModeFlat {
		t.Fatalf("modo %q %v", mode, err)
	}
	if err := svc.SetShippingMode(ctx, tx, orgID, store.ShippingModeZones); err != nil {
		t.Fatal(err)
	}
	_ = tx.Rollback()
	st, _ := svc.Ensure(ownerCtx(orgID, userID), ownerScope(orgID, userID))
	if st.ShippingMode != store.ShippingModeFlat {
		t.Fatalf("el rollback no deshizo el modo: %q", st.ShippingMode)
	}
	tx, _ = db.BeginTx(ctx, nil)
	if err := svc.SetShippingMode(ctx, tx, orgID, store.ShippingModeZones); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	st, _ = svc.Ensure(ownerCtx(orgID, userID), ownerScope(orgID, userID))
	if st.ShippingMode != store.ShippingModeZones {
		t.Fatalf("modo %q", st.ShippingMode)
	}
}

func TestModoDeDespacho_OrganizacionSinTienda(t *testing.T) {
	db := setupDB(t)
	svc := newService(db)
	tx, _ := db.BeginTx(context.Background(), nil)
	defer func() { _ = tx.Rollback() }()
	other := uuid.NewString()
	if _, err := svc.LockShippingMode(context.Background(), tx, other); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("lock: %v", err)
	}
	if err := svc.SetShippingMode(context.Background(), tx, other, store.ShippingModeZones); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("set: %v", err)
	}
}
