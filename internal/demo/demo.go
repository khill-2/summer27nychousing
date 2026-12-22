package demo

import (
	"context"
	"fmt"
	"golang.org/x/crypto/bcrypt"
	"summer27nychousing/internal/listing"
	"summer27nychousing/internal/store"
)

func Seed(db *store.Store) (map[string]string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte("demo"), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	if err := seedHomes(db); err != nil {
		return nil, err
	}
	return map[string]string{"Alex": string(hash), "Sam": string(hash)}, nil
}

func seedHomes(db *store.Store) error {
	ctx := context.Background()
	homes := []struct {
		area, note, start, stage string
		rent                     listing.Cents
	}{
		{"East Village", "Walk-up near Tompkins Square Park.", "2027-05-21", "Pass", 550000},
		{"Astoria", "Laundry in building. Ask about air conditioning.", "2027-05-30", "", 379000},
		{"Park Slope", "Two blocks from Prospect Park.", "2027-05-20", "Contacted", 465000},
		{"Chelsea", "Elevator, roof deck and a small office.", "2027-06-01", "", 530000},
		{"Greenpoint", "Sunny corner unit. Video tour available.", "2027-05-21", "Shortlist", 455000},
		{"Long Island City", "Furnished, near the 7 train.", "2027-05-15", "", 490000},
	}
	for i, h := range homes {
		id := fmt.Sprint(i + 1)
		c := listing.Candidate{
			Source:       listing.Source{Site: "example.org", SiteListingID: "/" + id, URL: "https://example.org/" + id},
			Price:        listing.Price{Rent: h.rent, Utilities: 12000, Cleaning: 15000, Fees: 9000},
			Available:    listing.Window{Start: h.start, End: "2027-08-21"},
			Neighborhood: h.area, Note: h.note, Beds: 2,
		}
		user := []string{"Alex", "Sam"}[i%2]
		if err := db.Add(ctx, c, user); err != nil {
			return err
		}
		if h.stage != "" {
			if err := db.Act(ctx, int64(i+1), 0, user, h.stage); err != nil {
				return err
			}
		}
	}
	return nil
}

// Homes returns a fixed guest dataset, separate from the shared database.
func Homes() ([]listing.Listing, error) {
	db, err := store.Open(":memory:")
	if err != nil {
		return nil, err
	}
	defer db.Close()
	if err = seedHomes(db); err != nil {
		return nil, err
	}
	return db.List(context.Background())
}
