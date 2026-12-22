package discovery

import (
	"context"
	"net/http"
	"summer27nychousing/internal/listing"
	"testing"
)

func TestWeekendDedup(t *testing.T) {
	calls := 0
	run := Weekends(func(_ context.Context, _ *http.Client, s listing.Settings) ([]Hit, int, bool, error) {
		calls++
		if calls == 2 {
			return nil, 0, false, context.DeadlineExceeded
		}
		return []Hit{{Home: listing.Candidate{Source: listing.Source{SiteListingID: "one"}, Available: s.Stay, Price: listing.Price{Rent: 500000}}}}, 1, false, nil
	})
	hits, n, partial, err := run(t.Context(), http.DefaultClient, listing.Summer())
	if err != nil || !partial || calls != 4 || n != 3 || len(hits) != 1 || hits[0].Home.Available.Nights() != 93 {
		t.Fatal(hits, n, partial, err)
	}
}
