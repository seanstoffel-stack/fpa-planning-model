package model

import (
	"fmt"
	"math"
	"strings"
)

// Money formats a dollar amount to the nearest dollar, with thousands
// separators. Negatives use accounting parentheses.
func Money(v float64) string {
	n := int64(math.Round(v))
	neg := n < 0
	if neg {
		n = -n
	}
	s := fmt.Sprintf("%d", n)
	var b strings.Builder
	for i, c := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(c)
	}
	if neg {
		return "($" + b.String() + ")"
	}
	return "$" + b.String()
}

// Num formats a unit count to the nearest unit.
func Num(v float64) string {
	n := int64(math.Round(v))
	neg := n < 0
	if neg {
		n = -n
	}
	s := fmt.Sprintf("%d", n)
	var b strings.Builder
	for i, c := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(c)
	}
	if neg {
		return "(" + b.String() + ")"
	}
	return b.String()
}

// Pct1 formats a ratio as a percent with one decimal place (8.2%).
func Pct1(v float64) string {
	return fmt.Sprintf("%.1f%%", v*100)
}

// Pct0, Pct2, and Pct3 are kept for older call sites and also use one decimal.
func Pct0(v float64) string { return Pct1(v) }
func Pct2(v float64) string { return Pct1(v) }
func Pct3(v float64) string { return Pct1(v) }

// Price formats a unit price in dollars and cents.
func Price(v float64) string {
	neg := v < 0
	if neg {
		v = -v
	}
	s := fmt.Sprintf("%.2f", v)
	if neg {
		return "($" + s + ")"
	}
	return "$" + s
}

func abs(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}

// NearMoney reports whether two dollar amounts round to the same dollar.
func NearMoney(a, b float64) bool {
	return math.Round(a) == math.Round(b)
}
