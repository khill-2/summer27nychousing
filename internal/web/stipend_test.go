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
		{Stipend{Gross: 100000, Rate: 4135}, 58650, 751350},
		{Stipend{Gross: 900000}, 900000, 0},
		{Stipend{Gross: 100000, Rate: 10000}, 0, 810000},
	} {
		if tc.plan.Net() != tc.net || tc.plan.Gap(listing.Summer()) != tc.gap {
			t.Fatal(tc)
		}
	}
}

func TestMonthlyBalance(t *testing.T) {
	p := Stipend{MonthlyPay: 500000, Gross: 200000, Rate: 2500}
	home := listing.Price{Rent: 400000, Utilities: 12000, Fees: 24000, Cleaning: 6000}
	if got := p.Left(3, home.Each(3)); got != 339000 {
		t.Fatal(got)
	}
	if got := p.Left(2, home.Each(2)); got != 361500 {
		t.Fatal(got)
	}
	if got := money(p.Left(3, 650005)); got != "-$1,000.05" {
		t.Fatal(got)
	}
	if p.AtBudget(listing.Summer()) != 280000 {
		t.Fatal("budget split")
	}
}
