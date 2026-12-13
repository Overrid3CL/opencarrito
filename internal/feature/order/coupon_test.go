package order_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/feature/coupon"
	"github.com/Overrid3CL/opencarrito/internal/feature/order"
	"github.com/Overrid3CL/opencarrito/internal/feature/publicapi"
)

func (f fixture) newCoupon(t *testing.T, in coupon.Input) coupon.Coupon {
	t.Helper()
	_, sc := f.owner()
	c, err := f.coupons.Create(context.Background(), sc, in)
	if err != nil {
		t.Fatalf("crear cupón: %v", err)
	}
	return c
}

func pct(code string, value int64) coupon.Input {
	return coupon.Input{Code: code, Kind: coupon.KindPercent, Value: value}
}

func intPtr(n int) *int { return &n }

func quoteJSON(items, method, couponJSON string) string {
	extra := ""
	if couponJSON != "" {
		extra = `, "coupon": ` + couponJSON
	}
	addr := ""
	if method == "delivery" {
		addr = `, "address": {"region": "RM", "comuna": "Ñuñoa"}`
	}
	return fmt.Sprintf(`{"items": %s, "shipping": {"method": %q%s}%s}`, items, method, addr, extra)
}

const dosNegras = `[{"id": "polera-negra", "quantity": 2}]`

func orderJSON(items, method, couponJSON string, total int64) string {
	extra := ""
	if couponJSON != "" {
		extra = `, "coupon": ` + couponJSON
	}
	addr := ""
	if method == "delivery" {
		addr = `, "address": {"line1": "Av. Siempre Viva 742", "comuna": "Ñuñoa", "region": "RM"}`
	}
	return fmt.Sprintf(`{"items": %s, "customer": {"email": "ana@example.com", "name": "Ana Rojas"},
	  "shipping": {"method": %q%s}, "expected_total": %d%s}`, items, method, addr, total, extra)
}

type quoteResp struct {
	DiscountTotal int64 `json:"discount_total"`
	Total         int64 `json:"total"`
	TaxIncluded   int64 `json:"tax_included"`
	Subtotal      int64 `json:"subtotal"`
	Coupon        *struct {
		Code        string `json:"code"`
		Applied     bool   `json:"applied"`
		Reason      string `json:"reason"`
		MinSubtotal int64  `json:"min_subtotal"`
	} `json:"coupon"`
}

func (f fixture) quote(t *testing.T, key, body string) quoteResp {
	t.Helper()
	rec := do(f.router(1000), http.MethodPost, publicapi.Prefix+"/quotes", key, body)
	if rec.Code != http.StatusOK {
		t.Fatalf("cotización %d %s", rec.Code, rec.Body.String())
	}
	var got quoteResp
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	return got
}

type errResp struct {
	Error struct {
		Code        string `json:"code"`
		Reason      string `json:"reason"`
		MinSubtotal int64  `json:"min_subtotal"`
		Fields      map[string]string
		Preview     *quoteResp `json:"preview"`
	} `json:"error"`
}

func errOf(t *testing.T, rec *httptest.ResponseRecorder) errResp {
	t.Helper()
	var e errResp
	if err := json.Unmarshal(rec.Body.Bytes(), &e); err != nil {
		t.Fatalf("json %v: %s", err, rec.Body.String())
	}
	return e
}

func (f fixture) orderCount(t *testing.T) int {
	t.Helper()
	var n int
	if err := f.db.QueryRow(`SELECT count(*) FROM orders WHERE org_id = $1`, f.orgID).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// --- specs/cupones: Descuento del cupón ---

func TestCupones_DescuentoDiezPorCiento(t *testing.T) {
	f := newFixture(t)
	f.newCoupon(t, pct("verano10", 10))
	got := f.quote(t, f.testKey, quoteJSON(dosNegras, "delivery", `"VERANO10"`))
	if got.DiscountTotal != 2598 || got.Total != 27372 || got.TaxIncluded != 4370 {
		t.Fatalf("totales %+v", got)
	}
	if got.Coupon == nil || got.Coupon.Code != "VERANO10" || !got.Coupon.Applied || got.Coupon.Reason != "" {
		t.Fatalf("cupón %+v", got.Coupon)
	}
}

func TestCupones_RedondeoHaciaAbajo(t *testing.T) {
	f := newFixture(t)
	f.configureStore(t, true, "3990", true)
	f.newCoupon(t, pct("QUINCE", 15))
	got := f.quote(t, f.testKey, quoteJSON(`[{"id": "polera-negra", "quantity": 1}]`, "pickup", `"QUINCE"`))
	if got.DiscountTotal != 1948 || got.Total != 11042 {
		t.Fatalf("totales %+v", got)
	}
}

func TestCupones_MontoFijo(t *testing.T) {
	f := newFixture(t)
	f.newCoupon(t, coupon.Input{Code: "CINCO", Kind: coupon.KindFixed, Value: 5000})
	got := f.quote(t, f.testKey, quoteJSON(dosNegras, "delivery", `"CINCO"`))
	if got.DiscountTotal != 5000 || got.Total != 24970 {
		t.Fatalf("totales %+v", got)
	}
}

func TestCupones_MontoFijoMayorQueElSubtotal(t *testing.T) {
	f := newFixture(t)
	f.newCoupon(t, coupon.Input{Code: "GRANDE", Kind: coupon.KindFixed, Value: 50000})
	got := f.quote(t, f.testKey, quoteJSON(dosNegras, "delivery", `"GRANDE"`))
	if got.DiscountTotal != 25980 || got.Total != 3990 {
		t.Fatalf("totales %+v", got)
	}
}

func TestCupones_CodigoEnMinusculasYConEspacios(t *testing.T) {
	f := newFixture(t)
	f.newCoupon(t, pct("VERANO10", 10))
	got := f.quote(t, f.testKey, quoteJSON(dosNegras, "delivery", `" verano10 "`))
	if got.Coupon == nil || !got.Coupon.Applied || got.Coupon.Code != "VERANO10" || got.DiscountTotal != 2598 {
		t.Fatalf("cotización %+v cupón %+v", got, got.Coupon)
	}
}

// --- specs/cupones: Cupón que no se aplica ---

func TestCupones_CodigoInexistenteAlCotizar(t *testing.T) {
	f := newFixture(t)
	got := f.quote(t, f.testKey, quoteJSON(dosNegras, "delivery", `"NOEXISTE"`))
	if got.DiscountTotal != 0 || got.Total != 29970 {
		t.Fatalf("totales %+v", got)
	}
	if got.Coupon == nil || got.Coupon.Code != "NOEXISTE" || got.Coupon.Applied || got.Coupon.Reason != "invalid" {
		t.Fatalf("cupón %+v", got.Coupon)
	}
}

func TestCupones_SinCuponLaCotizacionTraeNull(t *testing.T) {
	f := newFixture(t)
	rec := do(f.router(1000), http.MethodPost, publicapi.Prefix+"/quotes", f.testKey, quoteBody)
	if !strings.Contains(rec.Body.String(), `"coupon":null`) {
		t.Fatalf("falta coupon:null en %s", rec.Body.String())
	}
}

func TestCupones_CompraMinima(t *testing.T) {
	f := newFixture(t)
	in := pct("VERANO10", 10)
	in.MinSubtotal = 30000
	f.newCoupon(t, in)
	got := f.quote(t, f.testKey, quoteJSON(dosNegras, "delivery", `"VERANO10"`))
	if got.Coupon == nil || got.Coupon.Applied || got.Coupon.Reason != "min_subtotal" || got.Coupon.MinSubtotal != 30000 {
		t.Fatalf("cupón %+v", got.Coupon)
	}
	if got.DiscountTotal != 0 || got.Total != 29970 {
		t.Fatalf("totales %+v", got)
	}
}

func TestCupones_CuponVencido(t *testing.T) {
	f := newFixture(t)
	in := pct("VERANO10", 10)
	past := time.Now().Add(-time.Hour)
	in.EndsAt = &past
	f.newCoupon(t, in)
	got := f.quote(t, f.testKey, quoteJSON(dosNegras, "delivery", `"VERANO10"`))
	if got.Coupon == nil || got.Coupon.Applied || got.Coupon.Reason != "invalid" || got.DiscountTotal != 0 {
		t.Fatalf("cupón %+v", got.Coupon)
	}
}

func TestCupones_AunNoEmpieza(t *testing.T) {
	f := newFixture(t)
	in := pct("PRONTO", 10)
	future := time.Now().Add(24 * time.Hour)
	in.StartsAt = &future
	f.newCoupon(t, in)
	got := f.quote(t, f.testKey, quoteJSON(dosNegras, "delivery", `"PRONTO"`))
	if got.Coupon == nil || got.Coupon.Applied || got.Coupon.Reason != "invalid" {
		t.Fatalf("cupón %+v", got.Coupon)
	}
}

func TestCupones_TotalEnCero(t *testing.T) {
	f := newFixture(t)
	f.configureStore(t, true, "3990", true)
	f.newCoupon(t, pct("TODO", 100))
	got := f.quote(t, f.testKey, quoteJSON(`[{"id": "polera-negra", "quantity": 1}]`, "pickup", `"TODO"`))
	if got.Coupon == nil || got.Coupon.Applied || got.Coupon.Reason != "invalid" {
		t.Fatalf("cupón %+v", got.Coupon)
	}
	if got.DiscountTotal != 0 || got.Total != got.Subtotal || got.Total != 12990 {
		t.Fatalf("totales %+v", got)
	}
}

func TestCupones_PedidoConUnCuponInvalido(t *testing.T) {
	f := newFixture(t)
	before := f.orderCount(t)
	rec := do(f.router(100), http.MethodPost, publicapi.Prefix+"/orders", f.testKey,
		orderJSON(dosNegras, "delivery", `"NOEXISTE"`, 29970))
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status %d %s", rec.Code, rec.Body.String())
	}
	e := errOf(t, rec)
	if e.Error.Code != "coupon_invalid" || e.Error.Reason != "invalid" {
		t.Fatalf("error %+v", e.Error)
	}
	if f.orderCount(t) != before {
		t.Fatal("se creó un pedido")
	}
}

func TestCupones_PedidoConCompraMinimaInforma(t *testing.T) {
	f := newFixture(t)
	in := pct("VERANO10", 10)
	in.MinSubtotal = 30000
	f.newCoupon(t, in)
	rec := do(f.router(100), http.MethodPost, publicapi.Prefix+"/orders", f.testKey,
		orderJSON(dosNegras, "delivery", `"VERANO10"`, 29970))
	e := errOf(t, rec)
	if rec.Code != http.StatusUnprocessableEntity || e.Error.Code != "coupon_invalid" ||
		e.Error.Reason != "min_subtotal" || e.Error.MinSubtotal != 30000 {
		t.Fatalf("status %d %s", rec.Code, rec.Body.String())
	}
}

func TestCupones_FormaInvalida(t *testing.T) {
	f := newFixture(t)
	for name, raw := range map[string]string{
		"número":   `5`,
		"largo":    `"` + strings.Repeat("A", 41) + `"`,
		"vacío":    `""`,
		"objeto":   `{"code": "X"}`,
		"booleano": `true`,
	} {
		t.Run(name, func(t *testing.T) {
			for path, body := range map[string]string{
				"/quotes": quoteJSON(dosNegras, "delivery", raw),
				"/orders": orderJSON(dosNegras, "delivery", raw, 29970),
			} {
				rec := do(f.router(100), http.MethodPost, publicapi.Prefix+path, f.testKey, body)
				if rec.Code != http.StatusUnprocessableEntity {
					t.Fatalf("%s: status %d %s", path, rec.Code, rec.Body.String())
				}
				var e struct {
					Error struct {
						Code   string            `json:"code"`
						Fields map[string]string `json:"fields"`
					} `json:"error"`
				}
				if err := json.Unmarshal(rec.Body.Bytes(), &e); err != nil {
					t.Fatal(err)
				}
				if e.Error.Code != "validation_failed" || e.Error.Fields["coupon"] == "" {
					t.Fatalf("%s: %s", path, rec.Body.String())
				}
			}
		})
	}
}

func TestCupones_CodigoConFormaNoValidaSeTrataComoInexistente(t *testing.T) {
	f := newFixture(t)
	got := f.quote(t, f.testKey, quoteJSON(dosNegras, "delivery", `"10% off"`))
	if got.Coupon == nil || got.Coupon.Applied || got.Coupon.Reason != "invalid" {
		t.Fatalf("cupón %+v", got.Coupon)
	}
}

// --- specs/cupones: Deshabilitar y Editar no altera pedidos ---

func TestCupones_DeshabilitadoNoSeAplica(t *testing.T) {
	f := newFixture(t)
	c := f.newCoupon(t, pct("VERANO10", 10))
	_, sc := f.owner()
	if _, err := f.coupons.SetEnabled(context.Background(), sc, c.ID, false); err != nil {
		t.Fatal(err)
	}
	got := f.quote(t, f.testKey, quoteJSON(dosNegras, "delivery", `"VERANO10"`))
	if got.Coupon == nil || got.Coupon.Applied || got.Coupon.Reason != "invalid" {
		t.Fatalf("cupón %+v", got.Coupon)
	}
	if _, err := f.coupons.SetEnabled(context.Background(), sc, c.ID, true); err != nil {
		t.Fatal(err)
	}
	got = f.quote(t, f.testKey, quoteJSON(dosNegras, "delivery", `"VERANO10"`))
	if got.Coupon == nil || !got.Coupon.Applied {
		t.Fatalf("habilitado de nuevo: %+v", got.Coupon)
	}
}

func TestCupones_EditarNoAlteraPedidos(t *testing.T) {
	f := newFixture(t)
	c := f.newCoupon(t, pct("VERANO10", 10))
	created, _, err := f.svc.Create(context.Background(), f.principal(false), order.CreateInput{
		Items:          input("polera-negra", 2, "delivery", 27372).Items,
		Customer:       input("polera-negra", 2, "delivery", 27372).Customer,
		ShippingMethod: "delivery",
		Address:        input("polera-negra", 2, "delivery", 27372).Address,
		ExpectedTotal:  27372,
		Coupon:         strPtr("VERANO10"),
	})
	if err != nil {
		t.Fatal(err)
	}
	_, sc := f.owner()
	if _, err := f.coupons.Update(context.Background(), sc, c.ID, coupon.Input{Kind: coupon.KindPercent, Value: 20}); err != nil {
		t.Fatal(err)
	}
	got, err := f.svc.GetByID(context.Background(), f.orgID, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Totals.DiscountTotal != 2598 || got.CouponCode != "VERANO10" || got.Totals.Total != 27372 {
		t.Fatalf("pedido cambió: %+v", got.Totals)
	}
	// El cambio sí vale para pedidos nuevos.
	q := f.quote(t, f.testKey, quoteJSON(dosNegras, "delivery", `"VERANO10"`))
	if q.DiscountTotal != 5196 {
		t.Fatalf("20 %%: %+v", q)
	}
}

func strPtr(s string) *string { return &s }

// --- specs/cupones: El pedido guarda el cupón ---

func TestCupones_PedidoConCupon(t *testing.T) {
	f := newFixture(t)
	f.newCoupon(t, pct("VERANO10", 10))
	rec := do(f.router(100), http.MethodPost, publicapi.Prefix+"/orders", f.testKey,
		orderJSON(dosNegras, "delivery", `"verano10"`, 27372))
	if rec.Code != http.StatusCreated {
		t.Fatalf("status %d %s", rec.Code, rec.Body.String())
	}
	var got struct {
		Token         string `json:"token"`
		DiscountTotal int64  `json:"discount_total"`
		Total         int64  `json:"total"`
		Coupon        *struct {
			Code string `json:"code"`
		} `json:"coupon"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.DiscountTotal != 2598 || got.Total != 27372 || got.Coupon == nil || got.Coupon.Code != "VERANO10" {
		t.Fatalf("pedido %s", rec.Body.String())
	}
	// La consulta pública lo devuelve igual.
	read := do(f.router(100), http.MethodGet, publicapi.Prefix+"/orders/"+got.Token, f.testKey, "")
	if !strings.Contains(read.Body.String(), `"coupon":{"code":"VERANO10"}`) || !strings.Contains(read.Body.String(), `"discount_total":2598`) {
		t.Fatalf("GET %s", read.Body.String())
	}
	var code string
	var discount int64
	var hasID bool
	if err := f.db.QueryRow(`SELECT coupon_code, discount_total, coupon_id IS NOT NULL FROM orders WHERE org_id = $1`, f.orgID).Scan(&code, &discount, &hasID); err != nil {
		t.Fatal(err)
	}
	if code != "VERANO10" || discount != 2598 || !hasID {
		t.Fatalf("fila %s %d %v", code, discount, hasID)
	}
}

func TestCupones_TotalEsperadoSinElDescuento(t *testing.T) {
	f := newFixture(t)
	f.newCoupon(t, pct("VERANO10", 10))
	before := f.orderCount(t)
	rec := do(f.router(100), http.MethodPost, publicapi.Prefix+"/orders", f.testKey,
		orderJSON(dosNegras, "delivery", `"VERANO10"`, 29970))
	e := errOf(t, rec)
	if rec.Code != http.StatusConflict || e.Error.Code != "total_changed" || e.Error.Preview == nil ||
		e.Error.Preview.DiscountTotal != 2598 || e.Error.Preview.Total != 27372 {
		t.Fatalf("status %d %s", rec.Code, rec.Body.String())
	}
	if f.orderCount(t) != before {
		t.Fatal("se creó un pedido")
	}
}

func TestCupones_PedidoSinCupon(t *testing.T) {
	f := newFixture(t)
	rec := do(f.router(100), http.MethodPost, publicapi.Prefix+"/orders", f.testKey, orderBody)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status %d %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"coupon":null`) || !strings.Contains(rec.Body.String(), `"discount_total":0`) {
		t.Fatalf("cuerpo %s", rec.Body.String())
	}
}

// --- specs/pedidos: Orden de las validaciones ---

func TestOrdenDeLasValidaciones_CarritoAntesQueCupon(t *testing.T) {
	f := newFixture(t)
	body := orderJSON(`[{"id": "polera-roja", "quantity": 1}]`, "delivery", `"NOEXISTE"`, 100)
	rec := do(f.router(100), http.MethodPost, publicapi.Prefix+"/orders", f.testKey, body)
	if rec.Code != http.StatusUnprocessableEntity || codeOf(t, rec) != "cart_invalid" {
		t.Fatalf("status %d %s", rec.Code, rec.Body.String())
	}
}

func TestOrdenDeLasValidaciones_CuponAntesQueTotalEsperado(t *testing.T) {
	f := newFixture(t)
	rec := do(f.router(100), http.MethodPost, publicapi.Prefix+"/orders", f.testKey,
		orderJSON(dosNegras, "delivery", `"NOEXISTE"`, 1))
	if rec.Code != http.StatusUnprocessableEntity || codeOf(t, rec) != "coupon_invalid" {
		t.Fatalf("status %d %s", rec.Code, rec.Body.String())
	}
}

// --- specs/cupones: Tope de usos ---

func createWithCoupon(f fixture, live bool, code string, total int64) (order.Order, error) {
	in := input("polera-negra", 2, "delivery", total)
	in.Coupon = &code
	o, _, err := f.svc.Create(context.Background(), f.principal(live), in)
	return o, err
}

func isCouponInvalid(err error) bool {
	var ce *order.CouponError
	return errors.As(err, &ce)
}

func TestCupones_UltimoUso(t *testing.T) {
	f := newFixture(t)
	in := pct("UNICO", 10)
	in.MaxUses = intPtr(1)
	f.newCoupon(t, in)
	if _, err := createWithCoupon(f, false, "UNICO", 27372); err != nil {
		t.Fatal(err)
	}
	rec := do(f.router(100), http.MethodPost, publicapi.Prefix+"/orders", f.testKey,
		orderJSON(dosNegras, "delivery", `"UNICO"`, 27372))
	if rec.Code != http.StatusUnprocessableEntity || codeOf(t, rec) != "coupon_invalid" {
		t.Fatalf("status %d %s", rec.Code, rec.Body.String())
	}
	// La cotización ya lo informa agotado.
	got := f.quote(t, f.testKey, quoteJSON(dosNegras, "delivery", `"UNICO"`))
	if got.Coupon == nil || got.Coupon.Applied || got.Coupon.Reason != "invalid" {
		t.Fatalf("cupón %+v", got.Coupon)
	}
}

func TestCupones_DosPedidosSimultaneos(t *testing.T) {
	f := newFixture(t)
	for i := 0; i < 20; i++ {
		code := fmt.Sprintf("CARRERA%d", i)
		in := pct(code, 10)
		in.MaxUses = intPtr(1)
		f.newCoupon(t, in)

		var wg sync.WaitGroup
		start := make(chan struct{})
		errs := make([]error, 2)
		for g := range errs {
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-start
				_, errs[g] = createWithCoupon(f, false, code, 27372)
			}()
		}
		close(start)
		wg.Wait()

		ok, bad := 0, 0
		for _, err := range errs {
			switch {
			case err == nil:
				ok++
			case isCouponInvalid(err):
				bad++
			default:
				t.Fatalf("iteración %d: error inesperado %v", i, err)
			}
		}
		if ok != 1 || bad != 1 {
			t.Fatalf("iteración %d: %d creados y %d rechazados, quería 1 y 1", i, ok, bad)
		}
		var n int
		if err := f.db.QueryRow(`SELECT count(*) FROM orders WHERE org_id = $1 AND coupon_code = $2`, f.orgID, code).Scan(&n); err != nil || n != 1 {
			t.Fatalf("iteración %d: %d pedidos con el cupón (%v)", i, n, err)
		}
	}
}

func TestCupones_ElPedidoVence(t *testing.T) {
	f := newFixture(t)
	in := pct("UNICO", 10)
	in.MaxUses = intPtr(1)
	f.newCoupon(t, in)
	o, err := createWithCoupon(f, false, "UNICO", 27372)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := createWithCoupon(f, false, "UNICO", 27372); !isCouponInvalid(err) {
		t.Fatalf("segundo pedido: %v", err)
	}
	// Vence sin pagarse.
	if _, err := f.db.Exec(`UPDATE orders SET expires_at = $2 WHERE id = $1`, o.ID, time.Now().Add(-time.Minute)); err != nil {
		t.Fatal(err)
	}
	if n, err := f.svc.ExpireDue(context.Background(), time.Now()); err != nil || n < 1 {
		t.Fatalf("ExpireDue %d %v", n, err)
	}
	if _, err := createWithCoupon(f, false, "UNICO", 27372); err != nil {
		t.Fatalf("tras vencer el cupón debía poder usarse: %v", err)
	}
}

func TestCupones_PedidoPendienteVencidoSinMarcarNoCuenta(t *testing.T) {
	// Aunque ExpireDue aún no lo marcó (tiene un pago abierto o el job no corrió),
	// un pendiente con expires_at pasado no ocupa un uso.
	f := newFixture(t)
	in := pct("UNICO", 10)
	in.MaxUses = intPtr(1)
	f.newCoupon(t, in)
	o, err := createWithCoupon(f, false, "UNICO", 27372)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.db.Exec(`UPDATE orders SET expires_at = $2 WHERE id = $1`, o.ID, time.Now().Add(-time.Minute)); err != nil {
		t.Fatal(err)
	}
	if _, err := createWithCoupon(f, false, "UNICO", 27372); err != nil {
		t.Fatal(err)
	}
}

func TestCupones_PedidoCancelado(t *testing.T) {
	f := newFixture(t)
	in := pct("UNICO", 10)
	in.MaxUses = intPtr(1)
	f.newCoupon(t, in)
	o, err := createWithCoupon(f, false, "UNICO", 27372)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := createWithCoupon(f, false, "UNICO", 27372); !isCouponInvalid(err) {
		t.Fatalf("segundo pedido: %v", err)
	}
	ctx, sc := f.owner()
	if _, err := f.svc.Cancel(ctx, sc, o.ID, order.CancelInput{ExpectedStatus: order.StatusPendingPayment}); err != nil {
		t.Fatal(err)
	}
	if _, err := createWithCoupon(f, false, "UNICO", 27372); err != nil {
		t.Fatalf("tras cancelar el cupón debía poder usarse: %v", err)
	}
}

func TestCupones_PedidoPagadoSiCuenta(t *testing.T) {
	f := newFixture(t)
	in := pct("UNICO", 10)
	in.MaxUses = intPtr(1)
	f.newCoupon(t, in)
	o, err := createWithCoupon(f, true, "UNICO", 27372)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.db.Exec(`UPDATE orders SET status = 'paid', paid_at = now(), expires_at = $2 WHERE id = $1`, o.ID, time.Now().Add(-time.Hour)); err != nil {
		t.Fatal(err)
	}
	if _, err := createWithCoupon(f, true, "UNICO", 27372); !isCouponInvalid(err) {
		t.Fatalf("un pedido pagado siempre cuenta: %v", err)
	}
}

func TestCupones_ModoDePrueba(t *testing.T) {
	f := newFixture(t)
	in := pct("UNICO", 10)
	in.MaxUses = intPtr(1)
	f.newCoupon(t, in)
	o, err := createWithCoupon(f, false, "UNICO", 27372)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.db.Exec(`UPDATE orders SET status = 'paid', paid_at = now() WHERE id = $1`, o.ID); err != nil {
		t.Fatal(err)
	}
	// Pagado con la clave de prueba: la clave real lo usa sin problema.
	rec := do(f.router(100), http.MethodPost, publicapi.Prefix+"/orders", f.liveKey,
		orderJSON(dosNegras, "delivery", `"UNICO"`, 27372))
	if rec.Code != http.StatusCreated {
		t.Fatalf("status %d %s", rec.Code, rec.Body.String())
	}
	// Y ahora el modo real está agotado, el de prueba también.
	if _, err := createWithCoupon(f, true, "UNICO", 27372); !isCouponInvalid(err) {
		t.Fatalf("real: %v", err)
	}
	if _, err := createWithCoupon(f, false, "UNICO", 27372); !isCouponInvalid(err) {
		t.Fatalf("prueba: %v", err)
	}
}

func TestCupones_ElConteoDeUsosSeparaPorModo(t *testing.T) {
	f := newFixture(t)
	c := f.newCoupon(t, pct("VERANO10", 10))
	for _, live := range []bool{false, true, true} {
		if _, err := createWithCoupon(f, live, "VERANO10", 27372); err != nil {
			t.Fatal(err)
		}
	}
	usage, err := f.svc.CouponUsage(context.Background(), f.orgID, []string{c.ID}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if usage[c.ID].Live != 2 || usage[c.ID].Test != 1 {
		t.Fatalf("usos %+v", usage[c.ID])
	}
}

// --- specs/cupones: Aislamiento ---

func TestCupones_CuponDeOtraTienda(t *testing.T) {
	a := newFixture(t)
	b := newFixture(t)
	a.newCoupon(t, pct("VERANO10", 10))
	got := b.quote(t, b.testKey, quoteJSON(dosNegras, "delivery", `"VERANO10"`))
	if got.Coupon == nil || got.Coupon.Applied || got.Coupon.Reason != "invalid" || got.DiscountTotal != 0 {
		t.Fatalf("cupón %+v", got.Coupon)
	}
	rec := do(b.router(100), http.MethodPost, publicapi.Prefix+"/orders", b.testKey,
		orderJSON(dosNegras, "delivery", `"VERANO10"`, 27372))
	if rec.Code != http.StatusUnprocessableEntity || codeOf(t, rec) != "coupon_invalid" {
		t.Fatalf("status %d %s", rec.Code, rec.Body.String())
	}
	// El mismo código puede existir en las dos tiendas, con valores distintos.
	b.newCoupon(t, pct("VERANO10", 50))
	if g := a.quote(t, a.testKey, quoteJSON(dosNegras, "delivery", `"VERANO10"`)); g.DiscountTotal != 2598 {
		t.Fatalf("A: %+v", g)
	}
	if g := b.quote(t, b.testKey, quoteJSON(dosNegras, "delivery", `"VERANO10"`)); g.DiscountTotal != 12990 {
		t.Fatalf("B: %+v", g)
	}
}
