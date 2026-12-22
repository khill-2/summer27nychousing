package store

import (
	"path/filepath"
	"summer27nychousing/internal/listing"
	"testing"
)

func TestSharedDecisions(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.db")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	ctx := t.Context()
	c := listing.Candidate{Available: listing.Summer().Stay, Price: listing.Price{Rent: 12345}, Source: listing.Source{Site: "example.org", SiteListingID: "1"}}
	if err = s.Add(ctx, c, "a"); err != nil {
		t.Fatal(err)
	}
	if err = s.Add(ctx, c, "b"); err != ErrDuplicate {
		t.Fatal(err)
	}
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	for i, act := range []string{"Shortlist", "Contacted", "Gone", "Undo", "Undo"} {
		if err = s.Act(ctx, 1, int64(i), "b", act); err != nil {
			t.Fatal(err)
		}
	}
	if err = s.Act(ctx, 1, 4, "a", "Undo"); err != ErrConflict {
		t.Fatal(err)
	}
	rows, err := s.List(ctx)
	if err != nil || len(rows) != 1 || rows[0].Action != "Shortlist" || rows[0].Actor != "b" || rows[0].AddedBy != "a" || rows[0].Rent != 12345 {
		t.Fatalf("%+v %v", rows, err)
	}
}
