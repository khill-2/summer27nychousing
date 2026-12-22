package web

import (
	"cmp"
	"net/url"
	"slices"
	"strings"
	"summer27nychousing/internal/commute"
	"summer27nychousing/internal/listing"
)

func search(rows []listing.Listing, f url.Values, s listing.Settings) []listing.Listing {
	q := strings.ToLower(strings.TrimSpace(f.Get("q")))
	results := make([]listing.Listing, 0, len(rows))
	plans := s.Plans()
	review := f.Get("commute") == "review"
	for _, l := range rows {
		l.Trips = l.JourneysTo(plans)
		if l.Trips.Fits() == review {
			continue
		}
		if !strings.Contains(strings.ToLower(strings.Join([]string{l.Neighborhood, l.Site, l.Address, l.Note, l.AddedBy}, " ")), q) {
			continue
		}
		switch f.Get("stage") {
		case "active":
			if l.Status != listing.Active {
				continue
			}
		case "archived":
			if l.Status == listing.Active {
				continue
			}
		case "Shortlist", "Contacted":
			if l.Action != f.Get("stage") {
				continue
			}
		}
		if f.Has("budget") && l.Monthly(s.Months) > s.Budget {
			continue
		}
		if f.Has("beds") && l.Beds < s.Bedrooms {
			continue
		}
		fit := s.Stay.Fit(l.Available)
		if f.Get("fit") == "full" && fit != "Full fit" || f.Get("fit") == "flex" && fit == "No fit" {
			continue
		}
		results = append(results, l)
	}
	if f.Get("sort") == "commute" {
		slices.SortStableFunc(results, func(a, b listing.Listing) int {
			return cmp.Compare(max(a.Trips.First.Minutes, a.Trips.Second.Minutes), max(b.Trips.First.Minutes, b.Trips.Second.Minutes))
		})
	}
	if f.Get("sort") == "value" && !review && s.Budget > 0 {
		// Weight rent and the more constrained trip equally relative to their caps.
		score := func(l listing.Listing) float64 {
			return float64(l.Monthly(s.Months))/float64(s.Budget) + max(float64(l.Trips.First.Minutes)/commute.DatadogLimit, float64(l.Trips.Second.Minutes)/commute.CitiLimit)
		}
		slices.SortStableFunc(results, func(a, b listing.Listing) int { return cmp.Compare(score(a), score(b)) })
	}
	if f.Get("sort") == "price" {
		slices.SortStableFunc(results, func(a, b listing.Listing) int {
			return cmp.Compare(a.Monthly(s.Months), b.Monthly(s.Months))
		})
	}
	return results
}
