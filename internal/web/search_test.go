package web

import (
	"net/url"
	"summer27nychousing/internal/demo"
	"summer27nychousing/internal/listing"
	"testing"
)

func TestSearch(t *testing.T) {
	s := demo.Settings()
	a := listing.Listing{ID: 1, Status: listing.Active, Action: "Shortlist"}
	a.Lat, a.Lng = 40.7402, -73.9988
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
	for query, id := range map[string]int64{"q=EAST&beds&budget&fit=full": 1, "sort=value": 2, "fit=flex&sort=price": 2, "stage=archived": 2, "stage=Shortlist": 1, "stage=active": 1} {
		f, _ := url.ParseQuery(query)
		got := search([]listing.Listing{a, b}, f, s)
		if len(got) == 0 || got[0].ID != id {
			t.Errorf("%s got %v", query, got)
		}
	}
}

func TestCommuteReview(t *testing.T) {
	s := demo.Settings()
	rows := make([]listing.Listing, 4)
	rows[0].Lat, rows[0].Lng = 40.7402, -73.9988
	rows[1].Lat, rows[1].Lng = 40.712, -74.016 // only the second commute fits
	rows[2].Lat, rows[2].Lng = 40.69, -73.99   // outside Manhattan
	if got := search(rows, nil, s); len(got) != 1 || !got[0].Trips.Fits() {
		t.Fatal(got)
	}
	if got := search(rows, url.Values{"commute": {"review"}}, s); len(got) != 3 || got[0].Trips.Second.Minutes > 20 || got[0].Trips.First.Minutes <= 25 {
		t.Fatal(got)
	}
	if !rows[0].Trips.Pending() {
		t.Fatal("search mutated shared rows")
	}
}
