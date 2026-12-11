package apiv1

import (
	"bytes"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/Overrid3CL/opencarrito/internal/feature/catalog"
	"github.com/Overrid3CL/opencarrito/internal/platform/amount"
)

var errNotObject = errors.New("no es un objeto JSON")

type optionBody struct {
	Name   *string           `json:"name"`
	Values []json.RawMessage `json:"values"`
}

type optionValueBody struct {
	Name       *string         `json:"name"`
	PriceDelta json.RawMessage `json:"price_delta"`
}

// parseOptions valida products[i].options. Devuelve nil si no hay opciones o si
// algo falló (los errores quedan en fields con la ruta del campo).
func parseOptions(raw json.RawMessage, i int, price amount.Minor, priceOK bool, fields *validationError) []catalog.Option {
	path := fieldPath(i, "options")
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || string(trimmed) == "null" {
		return nil
	}
	var list []json.RawMessage
	if err := json.Unmarshal(trimmed, &list); err != nil {
		fields.add(path, "Las opciones deben ser un arreglo.")
		return nil
	}
	if len(list) > catalog.MaxOptions {
		fields.add(path, "Un producto admite hasta 5 opciones.")
		return nil
	}
	before := len(fields.Fields)
	out := make([]catalog.Option, 0, len(list))
	names := map[string]bool{}
	for j, rawOpt := range list {
		opt := parseOption(rawOpt, path+"["+itoa(j)+"]", names, fields)
		out = append(out, opt)
	}
	if len(fields.Fields) > before {
		return nil
	}
	if priceOK && price >= 1 {
		lowest, highest := catalog.PriceRange(price, out)
		if lowest < 1 || highest > int64(amount.Max) {
			fields.add(path, "Con las opciones el precio de una combinación debe quedar entre 1 y 999999999999.")
			return nil
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func parseOption(raw json.RawMessage, path string, names map[string]bool, fields *validationError) catalog.Option {
	var body optionBody
	if err := strictUnmarshal(raw, &body); err != nil {
		fields.add(path, "La opción debe ser un objeto con name y values.")
		return catalog.Option{}
	}
	opt := catalog.Option{}
	if name, ok := optionName(body.Name); !ok {
		fields.add(path+".name", "El nombre de la opción admite de 1 a 50 caracteres, sin caracteres de control.")
	} else if names[name] {
		fields.add(path+".name", "Ese nombre de opción está repetido en el producto.")
	} else {
		names[name] = true
		opt.Name = name
	}
	if n := len(body.Values); n < 1 || n > catalog.MaxOptionValues {
		fields.add(path+".values", "Cada opción admite de 1 a 50 valores.")
		return opt
	}
	seen := map[string]bool{}
	opt.Values = make([]catalog.OptionValue, 0, len(body.Values))
	for k, rawVal := range body.Values {
		vpath := path + ".values[" + itoa(k) + "]"
		var vb optionValueBody
		if err := strictUnmarshal(rawVal, &vb); err != nil {
			fields.add(vpath, "El valor debe ser un objeto con name y price_delta.")
			continue
		}
		val := catalog.OptionValue{}
		if name, ok := optionName(vb.Name); !ok {
			fields.add(vpath+".name", "El nombre del valor admite de 1 a 50 caracteres, sin caracteres de control.")
		} else if seen[name] {
			fields.add(vpath+".name", "Ese valor está repetido en la opción.")
		} else {
			seen[name] = true
			val.Name = name
		}
		if delta, ok := parsePriceDelta(vb.PriceDelta); !ok {
			fields.add(vpath+".price_delta", "El modificador debe ser un entero en pesos, entre -999999999999 y 999999999999.")
		} else {
			val.PriceDelta = delta
		}
		opt.Values = append(opt.Values, val)
	}
	return opt
}

// strictUnmarshal rechaza campos desconocidos y todo lo que no sea un objeto.
func strictUnmarshal(raw json.RawMessage, dst any) error {
	if !bytes.HasPrefix(bytes.TrimSpace(raw), []byte("{")) {
		return errNotObject
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	return dec.Decode(dst)
}

// optionName recorta y exige de 1 a 50 caracteres sin caracteres de control.
func optionName(p *string) (string, bool) {
	if p == nil {
		return "", false
	}
	name := strings.TrimSpace(*p)
	n := utf8.RuneCountInString(name)
	if n < 1 || n > catalog.MaxOptionNameLen {
		return "", false
	}
	for _, r := range name {
		if unicode.IsControl(r) {
			return "", false
		}
	}
	return name, true
}

// parsePriceDelta acepta un entero JSON (sin decimales ni exponente), con signo.
// Si falta o es null vale 0.
func parsePriceDelta(raw json.RawMessage) (int64, bool) {
	s := strings.TrimSpace(string(raw))
	if s == "" || s == "null" {
		return 0, true
	}
	digits := strings.TrimPrefix(s, "-")
	if digits == "" || (len(digits) > 1 && digits[0] == '0') {
		return 0, false
	}
	for _, c := range digits {
		if c < '0' || c > '9' {
			return 0, false
		}
	}
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil || n < -catalog.MaxOptionPriceDelta || n > catalog.MaxOptionPriceDelta {
		return 0, false
	}
	return n, true
}
