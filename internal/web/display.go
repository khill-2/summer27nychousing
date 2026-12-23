package web

import (
	"strings"
	"time"

	"summer27nychousing/internal/listing"
)

func shortDate(raw string) string {
	date, err := time.Parse(time.DateOnly, raw)
	if err != nil {
		return raw
	}
	return date.Format("Jan 2")
}
func money(c listing.Cents) string {
	if c < 0 {
		return "-" + money(-c)
	}
	whole, frac, _ := strings.Cut(c.String()[1:], ".")
	for i := len(whole) - 3; i > 0; i -= 3 {
		whole = whole[:i] + "," + whole[i:]
	}
	if frac != "00" {
		whole += "." + frac
	}
	return "$" + whole
}

// Marketplace takes whole dollars in its search query.
func (v view) BudgetDollars() int64 { return int64(v.Budget / 100) }
