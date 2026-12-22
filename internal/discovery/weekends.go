package discovery

import (
	"context"
	"net/http"

	"summer27nychousing/internal/listing"
)

// Weekends checks date-sensitive providers serially within the shared
// deadline. Count returned rows but store just one quote per source ID.
func Weekends(search Search) Search {
	return func(ctx context.Context, client *http.Client, s listing.Settings) ([]Hit, int, bool, error) {
		var hits []Hit
		index := map[string]int{}
		checked, successes := 0, 0
		partial := false
		var lastErr error
		for _, w := range s.TravelOptions() {
			if ctx.Err() != nil {
				lastErr = ctx.Err()
				partial = true
				break
			}
			q := s
			q.Stay = w
			results, n, limited, err := search(ctx, client, q)
			checked += n
			partial = partial || limited || err != nil
			if err != nil {
				lastErr = err
				continue
			}
			successes++
			for _, h := range results {
				id := h.Home.SiteListingID
				if i, ok := index[id]; ok {
					if better(h.Home, hits[i].Home, s.Stay) {
						hits[i] = h
					}
					continue
				}
				index[id] = len(hits)
				hits = append(hits, h)
			}
		}
		if successes == 0 {
			return nil, checked, false, lastErr
		}
		return hits, checked, partial, nil
	}
}

func better(a, b listing.Candidate, stay listing.Window) bool {
	fullA, fullB := stay.Fit(a.Available) == "Full fit", stay.Fit(b.Available) == "Full fit"
	if fullA != fullB {
		return fullA
	}
	if a.Rent != b.Rent {
		return a.Rent < b.Rent
	}
	return a.Available.Nights() > b.Available.Nights()
}
