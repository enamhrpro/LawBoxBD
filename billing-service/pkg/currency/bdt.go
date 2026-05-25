package currency

import (
	"fmt"
	"math"
)

const (
	BDT    = "BDT"
	Symbol = "৳"
)

// Format returns a human-readable BDT amount string, e.g. "৳ 1,200.00".
func Format(amount float64) string {
	return fmt.Sprintf("%s %.2f", Symbol, amount)
}

// Round rounds amount to 2 decimal places (standard for BDT).
func Round(amount float64) float64 {
	return math.Round(amount*100) / 100
}

// Balance computes the outstanding balance, floored at zero.
func Balance(total, paid float64) float64 {
	b := Round(total - paid)
	if b < 0 {
		return 0
	}
	return b
}
