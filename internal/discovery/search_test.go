package discovery

import (
	"summer27nychousing/internal/commute"
	"summer27nychousing/internal/listing"
	"testing"
)

func TestCorridor(t *testing.T) {
	for _, tc := range []struct {
		lat, lng float64
		want     bool
	}{
		{40.707, -74.011, true}, {40.757, -73.985, true}, {40.768, -73.983, true}, {40.769, -73.963, false}, {40.792, -73.971, false},
	} {
		if inCorridor(tc.lat, tc.lng) != tc.want {
			t.Errorf("unexpected search boundary for %v", tc)
		}
	}
}

func TestReasons(t *testing.T) {
	s := listing.Summer()
	s.Offices[0].Point = commute.Point{Lat: 40.756, Lng: -73.990}
	s.Offices[1].Point = commute.Point{Lat: 40.721, Lng: -74.011}
	reject := screen(s)
	c := listing.Candidate{Price: listing.Price{Rent: s.Budget}, Beds: 2, Lat: 40.7402, Lng: -73.9988, Available: s.Stay}
	if got := reject(c); got != "" {
		t.Fatal(got)
	}
	for want, change := range map[string]func(*listing.Candidate){
		"price":    func(c *listing.Candidate) { c.Rent++ },
		"bedrooms": func(c *listing.Candidate) { c.Beds = 1 },
		"dates":    func(c *listing.Candidate) { c.Available.Start = "2027-07-01" },
		"location": func(c *listing.Candidate) { c.Lat = 40.82 },
		"commute":  func(c *listing.Candidate) { c.Lat = 40.742; c.Lng = -73.974 },
	} {
		h := c
		change(&h)
		if got := reject(h); got != want {
			t.Errorf("got %s want %s", got, want)
		}
	}
}
