package web

import (
	"net/url"
	"summer27nychousing/internal/listing"
	"testing"
)

func TestSearch(t *testing.T) {
	s := listing.Summer()
	a := listing.Listing{ID: 1, Status: listing.Active, Action: "Shortlist"}
	a.Neighborhood = "East Village"
	a.Available = s.Stay
	a.Beds = 2
	a.Rent = s.Budget
	b := a
	b.ID = 2
	b.Rent--
	b.Action = "Pass"
	b.Status = listing.Hidden
	b.Available.Start = "2027-06-04"
	for query, id := range map[string]int64{"q=EAST&beds&budget&fit=full": 1, "fit=flex&sort=price": 2, "stage=archived": 2, "stage=Shortlist": 1, "stage=active": 1} {
		f, _ := url.ParseQuery(query)
		got := search([]listing.Listing{a, b}, f, s)
		if len(got) == 0 || got[0].ID != id {
			t.Errorf("%s got %v", query, got)
		}
	}
}
