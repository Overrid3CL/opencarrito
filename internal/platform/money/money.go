package money

import (
	"math"
	"strings"
)

const DefaultCurrency = "USD"

// DecimalPlaces returns the number of fractional digits for display and rounding.
func DecimalPlaces(currency string) int {
	switch strings.ToUpper(strings.TrimSpace(currency)) {
	case "CLP", "JPY":
		return 0
	default:
		return 2
	}
}

// Round rounds amount to the precision implied by currency.
func Round(amount float64, currency string) float64 {
	dp := DecimalPlaces(currency)
	if dp == 0 {
		return math.Round(amount)
	}
	p := math.Pow10(dp)
	return math.Round(amount*p) / p
}

// IsWhole reports whether amount has no fractional part for the given currency.
func IsWhole(amount float64, currency string) bool {
	dp := DecimalPlaces(currency)
	if dp == 0 {
		return math.Abs(amount-math.Round(amount)) < 1e-9
	}
	p := math.Pow10(dp)
	return math.Abs(amount*p-math.Round(amount*p)) < 1e-9
}
