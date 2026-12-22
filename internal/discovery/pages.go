package discovery

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"summer27nychousing/internal/listing"
)

// Page carries parsed offers and counts of rows discarded before screening.
type Page struct {
	Offers                      []Hit
	More                        bool
	Invalid, Location, Bedrooms int
}

// Scan retries a failed page once inside the caller's deadline. The first
// unreadable page fails the source; later failures preserve complete pages.
func Scan(ctx context.Context, site string, s listing.Settings, limit int, load func(int) (Page, error)) ([]Hit, int, bool, error) {
	reject := screen(s)
	counts := map[string]int{}
	seen := map[string]bool{}
	var hits []Hit
	checked := 0
	defer func() {
		slog.Info("housing search", "site", site, "checked", checked, "eligible", len(hits), "rejected", counts)
	}()
	for page := 1; page <= limit; page++ {
		var p Page
		var err error
		for attempt := 1; attempt <= 2; attempt++ {
			p, err = load(page)
			if err == nil && p.Invalid > 0 && len(p.Offers)+p.Location+p.Bedrooms == 0 {
				err = errors.New("no recognizable listing fields")
			}
			if err == nil {
				break
			}
			slog.Warn("housing page unavailable", "site", site, "page", page, "attempt", attempt, "error", err)
			if attempt == 1 {
				select {
				case <-ctx.Done():
				case <-time.After(250 * time.Millisecond):
				}
				if ctx.Err() != nil {
					break
				}
			}
		}
		if err != nil {
			if page == 1 {
				return nil, 0, false, err
			}
			return hits, checked, true, nil
		}
		counts["invalid"] += p.Invalid
		counts["location"] += p.Location
		counts["bedrooms"] += p.Bedrooms
		checked += len(p.Offers) + p.Invalid + p.Location + p.Bedrooms
		for _, h := range p.Offers {
			if reason := reject(h.Home); reason != "" {
				counts[reason]++
				continue
			}
			if seen[h.Home.SiteListingID] {
				counts["duplicate"]++
				continue
			}
			seen[h.Home.SiteListingID] = true
			hits = append(hits, h)
		}
		if !p.More {
			return hits, checked, false, nil
		}
	}
	return hits, checked, true, nil
}
