// Package discovery applies the same search rules to all external inventories.
package discovery

import (
	"context"
	"net/http"
	"summer27nychousing/internal/listing"
)

type Search func(context.Context, *http.Client, listing.Settings) ([]Hit, int, bool, error)

// DropThreshold is the minimum combined monthly reduction worth revisiting.
const DropThreshold listing.Cents = 10000

type Hit struct {
	FromPrice bool
	PhotoURLs []string
	Title     string
	Home      listing.Candidate
}

// The Midtown edge follows the street grid roughly along 59th Street.
// The separate commute screen rejects points outside Manhattan.
func inCorridor(lat, lng float64) bool {
	return lat >= 40.699 && lat <= 40.7645-0.42*(lng+73.973)
}

func Screen(s listing.Settings) func(listing.Candidate) bool {
	plans := s.Plans()
	return func(c listing.Candidate) bool {
		return c.Rent > 0 && c.Monthly(s.Months) <= s.Budget && c.Beds >= s.Bedrooms &&
			inCorridor(c.Lat, c.Lng) && c.Available.Nights() > 0 && s.Stay.Fit(c.Available) != "No fit" && c.JourneysTo(plans).Fits()
	}
}
