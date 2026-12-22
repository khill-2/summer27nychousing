package demo

import (
	"context"

	"golang.org/x/crypto/bcrypt"
	"summer27nychousing/internal/commute"
	"summer27nychousing/internal/listing"
	"summer27nychousing/internal/store"
)

// Settings keeps public examples independent of either real destination.
func Settings() listing.Settings {
	s := listing.Summer()
	s.Offices = [2]commute.Office{
		{Name: "Datadog", Address: "Midtown (approx.)", Point: commute.Point{Lat: 40.756, Lng: -73.990}},
		{Name: "Citi", Address: "Tribeca (approx.)", Point: commute.Point{Lat: 40.721, Lng: -74.011}},
	}
	return s
}

func Seed(db *store.Store) (map[string]string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte("demo"), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	for _, home := range Homes() {
		if home.Available.End == "" {
			continue
		}
		if err := db.Add(context.Background(), home.Candidate, "Ohana"); err != nil {
			return nil, err
		}
	}
	return map[string]string{"Alex": string(hash), "Sam": string(hash)}, nil
}

// Homes keeps public examples separate from shared data, including unknown end dates.
func Homes() []listing.Listing {
	var rows []listing.Listing
	// Public Ohana snapshot. These rents exclude utilities and pins are approximate.
	homes := []struct {
		area, slug, title, start, end string
		rent                          listing.Cents
		lat, lng                      float64
	}{
		{"Nolita", "two-bedroom-with-patio-in-nolita", "Two Bedroom with Patio in Nolita", "2027-01-04", "2027-04-04", 518950, 40.72034846980733, -73.99548426799542},
		{"Little Italy", "charming-nolita--lil-italy-2-bedroom", "Charming Nolita / Lil Italy 2 Bedroom", "2027-01-07", "", 545700, 40.71869921351549, -73.99689584249691},
		{"Greenwich Village", "2-bedroom-in-greenwich-village-7-min-walk-from-nyu-ce462438", "2-bedroom in Greenwich Village, 7 min walk from NYU", "2027-01-01", "2027-05-15", 577800, 40.72742545557682, -73.9995195966718},
		{"Chelsea", "furnished-2-bedroom-apartment-in-chelsea-a81c0421", "Furnished 2-Bedroom Apartment in Chelsea", "2027-01-01", "2027-05-31", 647350, 40.743146633675245, -73.99750330382375},
		{"Flatiron", "fully-furnished-2-bedroom-loft-in-chelsea-flatiron-044420ec", "Fully Furnished 2-Bedroom Loft in Chelsea/Flatiron", "2026-12-01", "", 642000, 40.73803948485578, -73.99300943530865},
	}
	for i := len(homes) - 1; i >= 0; i-- {
		h := homes[i]
		path := "/listing/" + h.slug
		c := listing.Candidate{
			Source:    listing.Source{Site: "liveohana.ai", SiteListingID: path, URL: "https://liveohana.ai" + path},
			Price:     listing.Price{Rent: h.rent},
			Available: listing.Window{Start: h.start, End: h.end},
			Lat:       h.lat, Lng: h.lng, Neighborhood: h.area, Note: h.title, Beds: 2,
		}
		rows = append(rows, listing.Listing{Candidate: c, ID: int64(i + 1), Status: listing.Active})
	}
	return rows
}
