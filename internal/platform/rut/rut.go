package rut

import (
	"errors"
	"strings"
)

var ErrInvalid = errors.New("rut: invalid")

func Normalize(input string) (string, error) {
	cleaned := removeFormatting(input)

	if len(cleaned) < 2 {
		return "", ErrInvalid
	}

	body := cleaned[:len(cleaned)-1]
	dv := cleaned[len(cleaned)-1:]

	dv = strings.ToUpper(dv)
	if dv != "K" && !isDigit(rune(dv[0])) {
		return "", ErrInvalid
	}

	for _, c := range body {
		if !isDigit(c) {
			return "", ErrInvalid
		}
	}

	body = strings.TrimLeft(body, "0")

	if body == "" || len(body) > 8 {
		return "", ErrInvalid
	}

	expectedDV := calculateDV(body)
	if dv != expectedDV {
		return "", ErrInvalid
	}

	return body + "-" + dv, nil
}

func Valid(input string) bool {
	_, err := Normalize(input)
	return err == nil
}

// Format escribe un RUT ya normalizado («12345678-5») con puntos y guion
// («12.345.678-5»). Si el texto no tiene la forma normalizada lo devuelve igual.
func Format(normalized string) string {
	body, dv, ok := strings.Cut(normalized, "-")
	if !ok || body == "" || dv == "" {
		return normalized
	}
	for _, c := range body {
		if !isDigit(c) {
			return normalized
		}
	}
	var out strings.Builder
	for i, c := range body {
		if i > 0 && (len(body)-i)%3 == 0 {
			out.WriteByte('.')
		}
		out.WriteRune(c)
	}
	return out.String() + "-" + dv
}

func removeFormatting(s string) string {
	var result strings.Builder
	for _, c := range s {
		if c != '.' && c != ' ' && c != '-' {
			result.WriteRune(c)
		}
	}
	return result.String()
}

func isDigit(c rune) bool {
	return c >= '0' && c <= '9'
}

func calculateDV(body string) string {
	multipliers := []int{2, 3, 4, 5, 6, 7}
	sum := 0
	multiplierIdx := 0

	for i := len(body) - 1; i >= 0; i-- {
		digit := int(body[i] - '0')
		sum += digit * multipliers[multiplierIdx]
		multiplierIdx = (multiplierIdx + 1) % len(multipliers)
	}

	r := 11 - (sum % 11)

	if r == 11 {
		return "0"
	}
	if r == 10 {
		return "K"
	}
	return string(rune('0' + r))
}
