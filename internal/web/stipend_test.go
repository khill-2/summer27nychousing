package web

import (
	"summer27nychousing/internal/listing"
	"testing"
)

func TestHousingCash(t *testing.T) {
	for _, tc := range []struct {
		plan     Stipend
		net, gap listing.Cents
	}{
		{Stipend{100000, 4135}, 58650, 751350},
		{Stipend{900000, 0}, 900000, 0},
		{Stipend{100000, 10000}, 0, 810000},
	} {
		if tc.plan.Net() != tc.net || tc.plan.Gap(listing.Summer()) != tc.gap {
			t.Fatal(tc)
		}
	}
}
