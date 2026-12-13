// Package pricing calcula líneas y totales de un pedido. No toca la base ni HTTP.
package pricing

import (
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/Overrid3CL/opencarrito/internal/feature/catalog"
	"github.com/Overrid3CL/opencarrito/internal/platform/amount"
)

// Line es una línea de la petición: un producto, las opciones elegidas
// (nombre de opción → valor) y la cantidad.
type Line struct {
	ProductID string
	Quantity  int
	Options   map[string]string
}

// ChosenOption es una opción elegida con el modificador que el catálogo le
// asignaba al calcular. PriceDelta lleva signo.
type ChosenOption struct {
	Name       string
	Value      string
	PriceDelta int64
}

type PricedLine struct {
	ProductID string
	Name      string
	UnitPrice amount.Minor // precio del catálogo más los modificadores elegidos
	Quantity  int
	Total     amount.Minor
	URL       string
	ImageURL  string
	Options   []ChosenOption // en el orden de las opciones del producto
}

type Totals struct {
	Subtotal      amount.Minor
	DiscountTotal amount.Minor
	ShippingTotal amount.Minor
	Total         amount.Minor
	TaxIncluded   amount.Minor
}

type ItemProblem struct {
	ID          string
	Code        string // "not_found" | "options_invalid" | "duplicated" | "max_quantity_exceeded"
	MaxQuantity int    // solo con max_quantity_exceeded
	Index       int    // posición en Lines de la primera línea afectada
}

// Modos de despacho de la tienda. El vacío se trata como ModeFlat.
const (
	ModeFlat  = "flat"
	ModeZones = "zones"
)

// Motivos por los que un destino no tiene despacho (ShippingError.Reason).
const (
	ReasonNoZone   = "no_zone"
	ReasonTooHeavy = "too_heavy"
)

// ShippingError dice que el destino no tiene despacho: ningún área lo cubre
// (ReasonNoZone) o el peso del carrito no cabe en ninguna tarifa de su zona
// (ReasonTooHeavy). Compute lo devuelve después de validar el carrito.
type ShippingError struct{ Reason string }

func (e *ShippingError) Error() string {
	return "pricing: shipping destination unavailable: " + e.Reason
}

// Tier es una tarifa de una zona: hasta MaxWeightGrams cuesta Price. Un
// MaxWeightGrams nil es «sin límite de peso».
type Tier struct {
	MaxWeightGrams *int64
	Price          amount.Minor
}

// Zone es la zona ya resuelta para el destino, con sus tarifas.
type Zone struct {
	Name  string
	Tiers []Tier
}

type Shipping struct {
	Method   string       // "delivery" | "pickup"
	Mode     string       // ModeFlat | ModeZones; vacío es ModeFlat. Se ignora con pickup
	FlatCost amount.Minor // costo fijo de la tienda; solo con ModeFlat
	Zone     *Zone        // zona del destino; nil si no hay. Solo con ModeZones
}

// Motivos por los que un cupón no se aplica (CouponResult.Reason).
const (
	ReasonInvalid     = "invalid"
	ReasonMinSubtotal = "min_subtotal"
)

// Coupon es un cupón disponible que se intenta aplicar. Kind es "percent"
// (Value de 1 a 100) o "fixed" (Value en pesos).
type Coupon struct {
	Code        string
	Kind        string
	Value       int64
	MinSubtotal amount.Minor
}

// CouponResult dice qué pasó con el cupón pedido. MinSubtotal solo va con
// ReasonMinSubtotal.
type CouponResult struct {
	Code        string
	Applied     bool
	Reason      string
	MinSubtotal amount.Minor
}

type Input struct {
	Lines    []Line
	Products map[string]catalog.Product // lo que devolvió FindActive
	Shipping Shipping
	Coupon   *Coupon // solo llega si el cupón está disponible
}

type Result struct {
	Lines  []PricedLine
	Totals Totals
	Coupon *CouponResult // nil si no se pidió cupón
	// WeightGrams es la suma de peso × cantidad de las líneas. ZoneName es la
	// zona cobrada: solo con despacho en modo ModeZones.
	WeightGrams int64
	ZoneName    string
}

// Compute valida el carrito y calcula líneas y totales. Si hay problemas de
// carrito devuelve los problemas y un Result vacío. error es
// amount.ErrOutOfRange o un *ShippingError. El destino se evalúa con el carrito
// ya válido y antes del cupón.
func Compute(in Input) (Result, []ItemProblem, error) {
	priced, problems, err := checkCart(in.Lines, in.Products)
	if len(problems) > 0 {
		return Result{}, problems, nil
	}
	if err != nil {
		return Result{}, nil, err
	}

	weight := cartWeight(priced, in.Products)
	shipping, zoneName, err := shippingCost(in.Shipping, weight)
	if err != nil {
		return Result{}, nil, err
	}

	totals, couponResult, err := total(priced, shipping, in.Coupon)
	if err != nil {
		return Result{}, nil, err
	}
	return Result{
		Lines: priced, Totals: totals, Coupon: couponResult,
		WeightGrams: weight, ZoneName: zoneName,
	}, nil, nil
}

// cartWeight suma peso por cantidad de cada línea. Un producto sin peso aporta 0.
// Cada factor está acotado (peso ≤ 1 000 000, cantidad ≤ 999, ≤ 100 líneas), así
// que la suma cabe en int64.
func cartWeight(lines []PricedLine, products map[string]catalog.Product) int64 {
	var grams int64
	for _, ln := range lines {
		grams += int64(products[ln.ProductID].WeightGrams) * int64(ln.Quantity)
	}
	return grams
}

// shippingCost es el costo de envío y el nombre de la zona cobrada (vacío fuera
// del modo por zonas). Con retiro es 0 y no se evalúa ninguna zona.
func shippingCost(s Shipping, weight int64) (amount.Minor, string, error) {
	if s.Method != "delivery" {
		return 0, "", nil
	}
	if s.Mode != ModeZones {
		return s.FlatCost, "", nil
	}
	if s.Zone == nil {
		return 0, "", &ShippingError{Reason: ReasonNoZone}
	}
	tier, ok := pickTier(s.Zone.Tiers, weight)
	if !ok {
		return 0, "", &ShippingError{Reason: ReasonTooHeavy}
	}
	return tier.Price, s.Zone.Name, nil
}

// pickTier elige la tarifa de menor límite que alcanza para el peso (límite ≥
// peso); si ninguna alcanza, la de límite nulo; si tampoco hay, no hay tarifa.
func pickTier(tiers []Tier, weight int64) (Tier, bool) {
	var (
		best      Tier
		found     bool
		unlimited Tier
		hasUnlim  bool
	)
	for _, t := range tiers {
		if t.MaxWeightGrams == nil {
			unlimited, hasUnlim = t, true
			continue
		}
		if weight <= *t.MaxWeightGrams && (!found || *t.MaxWeightGrams < *best.MaxWeightGrams) {
			best, found = t, true
		}
	}
	if found {
		return best, true
	}
	return unlimited, hasUnlim
}

// checkCart valida las líneas contra los productos que FindActive devolvió,
// producto por producto en el orden de su primera aparición:
//  1. no está en el catálogo: un not_found;
//  2. por cada línea, una opción sin elegir, de más o con un valor que no
//     existe: options_invalid para esa línea;
//  3. dos líneas con las mismas opciones: un duplicated, en la primera;
//  4. sin problemas antes, si la suma de las cantidades de sus líneas supera
//     max_quantity: un max_quantity_exceeded.
//
// Cada problema lleva el índice de la primera línea afectada y salen ordenados
// por índice. Con problemas las líneas devueltas son nil. El error solo es
// amount.ErrOutOfRange (un precio unitario fuera de rango) y solo se informa si
// no hubo problemas.
func checkCart(lines []Line, products map[string]catalog.Product) ([]PricedLine, []ItemProblem, error) {
	byProduct := make(map[string][]int, len(lines))
	order := make([]string, 0, len(lines))
	for i, ln := range lines {
		if _, ok := byProduct[ln.ProductID]; !ok {
			order = append(order, ln.ProductID)
		}
		byProduct[ln.ProductID] = append(byProduct[ln.ProductID], i)
	}

	problems := make([]ItemProblem, 0)
	priced := make([]PricedLine, len(lines))
	var rangeErr error
	for _, id := range order {
		idxs := byProduct[id]
		prod, ok := products[id]
		if !ok {
			problems = append(problems, ItemProblem{ID: id, Code: "not_found", Index: idxs[0]})
			continue
		}
		before := len(problems)
		for _, i := range idxs {
			ln := lines[i]
			chosen, unit, valid := choose(prod, ln.Options)
			if !valid {
				problems = append(problems, ItemProblem{ID: id, Code: "options_invalid", Index: i})
				continue
			}
			if unit < 0 || unit > int64(amount.Max) {
				rangeErr = amount.ErrOutOfRange
				continue
			}
			// El desborde de la línea lo rechaza total. La línea igual sale
			// para que el llamador pueda llegar a ese paso.
			lineTotal, err := amount.Minor(unit).Mul(ln.Quantity)
			if err != nil {
				lineTotal = 0
			}
			priced[i] = PricedLine{
				ProductID: id,
				Name:      prod.Name,
				UnitPrice: amount.Minor(unit),
				Quantity:  ln.Quantity,
				Total:     lineTotal,
				URL:       prod.URL,
				ImageURL:  prod.ImageURL,
				Options:   chosen,
			}
		}
		problems = append(problems, duplicates(id, idxs, lines)...)
		if len(problems) > before || prod.MaxQuantity == nil {
			continue
		}
		sum := 0
		for _, i := range idxs {
			sum += lines[i].Quantity
		}
		if sum > *prod.MaxQuantity {
			problems = append(problems, ItemProblem{
				ID: id, Code: "max_quantity_exceeded", MaxQuantity: *prod.MaxQuantity, Index: idxs[0],
			})
		}
	}
	if len(problems) > 0 {
		sort.SliceStable(problems, func(a, b int) bool { return problems[a].Index < problems[b].Index })
		return nil, problems, nil
	}
	return priced, nil, rangeErr
}

// choose resuelve lo elegido contra las opciones del producto. valid es falso si
// falta una opción, sobra una o un valor no existe. unit es el precio base más
// los modificadores, en int64 (con 5 opciones no desborda).
func choose(prod catalog.Product, picked map[string]string) (chosen []ChosenOption, unit int64, valid bool) {
	if len(picked) != len(prod.Options) {
		return nil, 0, false
	}
	unit = int64(prod.Price)
	for _, opt := range prod.Options {
		value, ok := picked[opt.Name]
		if !ok {
			return nil, 0, false
		}
		idx := slices.IndexFunc(opt.Values, func(v catalog.OptionValue) bool { return v.Name == value })
		if idx < 0 {
			return nil, 0, false
		}
		delta := opt.Values[idx].PriceDelta
		chosen = append(chosen, ChosenOption{Name: opt.Name, Value: value, PriceDelta: delta})
		unit += delta
	}
	return chosen, unit, true
}

// duplicates devuelve un duplicated por cada combinación de opciones que
// aparece en más de una línea del producto, en la posición de su primera línea.
func duplicates(id string, idxs []int, lines []Line) []ItemProblem {
	if len(idxs) < 2 {
		return nil
	}
	first := make(map[string]int, len(idxs))
	reported := map[string]bool{}
	var out []ItemProblem
	for _, i := range idxs {
		key := comboKey(lines[i].Options)
		f, seen := first[key]
		if !seen {
			first[key] = i
			continue
		}
		if !reported[key] {
			reported[key] = true
			out = append(out, ItemProblem{ID: id, Code: "duplicated", Index: f})
		}
	}
	return out
}

// comboKey es una clave canónica de un conjunto de opciones elegidas.
func comboKey(picked map[string]string) string {
	keys := make([]string, 0, len(picked))
	for k := range picked {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	for _, k := range keys {
		b.WriteString(strconv.Quote(k))
		b.WriteByte('=')
		b.WriteString(strconv.Quote(picked[k]))
		b.WriteByte(';')
	}
	return b.String()
}

// total suma las líneas, aplica el cupón al subtotal y suma el envío. shipping
// es el costo fijo del despacho, o 0 si el pedido es retiro. Devuelve
// amount.ErrOutOfRange si alguna suma supera amount.Max.
func total(lines []PricedLine, shipping amount.Minor, cp *Coupon) (Totals, *CouponResult, error) {
	parts := make([]amount.Minor, 0, len(lines))
	for _, ln := range lines {
		lineTotal, err := ln.UnitPrice.Mul(ln.Quantity)
		if err != nil {
			return Totals{}, nil, err
		}
		parts = append(parts, lineTotal)
	}
	subtotal, err := amount.Sum(parts...)
	if err != nil {
		return Totals{}, nil, err
	}
	grand, err := amount.Sum(subtotal, shipping)
	if err != nil {
		return Totals{}, nil, err
	}
	discount, result := applyCoupon(cp, subtotal, shipping)
	grand -= discount
	_, vat := amount.VATIncluded(grand)
	return Totals{
		Subtotal:      subtotal,
		DiscountTotal: discount,
		ShippingTotal: shipping,
		Total:         grand,
		TaxIncluded:   vat,
	}, result, nil
}

// applyCoupon calcula el descuento sobre el subtotal (ADR-0013, puntos 4.4, 5 y
// 7). El despacho no se descuenta. Devuelve 0 si el cupón no se aplica.
func applyCoupon(cp *Coupon, subtotal, shipping amount.Minor) (amount.Minor, *CouponResult) {
	if cp == nil {
		return 0, nil
	}
	if subtotal < cp.MinSubtotal {
		return 0, &CouponResult{Code: cp.Code, Reason: ReasonMinSubtotal, MinSubtotal: cp.MinSubtotal}
	}
	var discount int64
	switch cp.Kind {
	case "percent":
		// subtotal ≤ amount.Max y Value ≤ 100: el producto cabe en int64.
		discount = int64(subtotal) * cp.Value / 100
	case "fixed":
		discount = cp.Value
	}
	if discount > int64(subtotal) {
		discount = int64(subtotal)
	}
	if int64(subtotal)-discount+int64(shipping) <= 0 {
		return 0, &CouponResult{Code: cp.Code, Reason: ReasonInvalid}
	}
	return amount.Minor(discount), &CouponResult{Code: cp.Code, Applied: true}
}
