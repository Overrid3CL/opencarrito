package shipping_test

import (
	"sync"
	"testing"
)

// La base impide dos zonas con el mismo área aunque el chequeo previo no la vea.
func TestIndiceUnicoDeAreasEnLaBase(t *testing.T) {
	e := newEnv(t)
	z := e.create(t, input("A", []string{"RM"}, nil, "", "1"))
	_, err := e.db.Exec(`INSERT INTO shipping_zones (id, org_id, name, created_at, updated_at) VALUES ('11111111-1111-1111-1111-111111111111', $1, 'B', now(), now())`, e.orgID)
	if err != nil {
		t.Fatal(err)
	}
	_, err = e.db.Exec(`INSERT INTO shipping_zone_areas (org_id, zone_id, region, comuna_code) VALUES ($1, '11111111-1111-1111-1111-111111111111', 'RM', '')`, e.orgID)
	if err == nil {
		t.Fatal("la base aceptó una región en dos zonas")
	}
	_ = z
}

// Dos altas simultáneas de la misma área: una gana y la otra recibe un error de campo.
func TestAltasSimultaneasDeLaMismaArea(t *testing.T) {
	e := newEnv(t)
	ctx, sc := e.ctx()
	var wg sync.WaitGroup
	errs := make([]error, 6)
	for i := range errs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, errs[i] = e.svc.Create(ctx, sc, input("Z"+string(rune('a'+i)), []string{"RM"}, nil, "", "1"))
		}()
	}
	wg.Wait()
	ok := 0
	for _, err := range errs {
		if err == nil {
			ok++
		}
	}
	zs, _ := e.svc.List(ctx, sc)
	if ok != 1 || len(zs) != 1 {
		t.Fatalf("ganaron %d, zonas %d (%v)", ok, len(zs), errs)
	}
}
