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

func TestPriceChanges(t *testing.T) {
	db, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := t.Context()
	c := listing.Candidate{Available: listing.Summer().Stay, Price: listing.Price{Rent: 12000}}
	if err = db.Add(ctx, c, "alex"); err != nil {
		t.Fatal(err)
	}
	c.Note = "Includes utilities"
	if err = db.Update(ctx, 1, 0, c, "sam"); err != nil {
		t.Fatal(err)
	}
	c.Rent = 11000
	if err = db.Update(ctx, 1, 0, c, "sam"); err != ErrConflict {
		t.Fatal(err)
	}
	if err = db.Update(ctx, 1, 1, c, "sam"); err != nil {
		t.Fatal(err)
	}
	history, err := db.History(ctx, 1)
	if err != nil || len(history) != 2 || history[0].Rent != 11000 || history[1].Actor != "alex" || history[0].Actor != "sam" {
		t.Fatal(history, err)
	}
}

func TestQueue(t *testing.T) {
	db, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := t.Context()
	src := listing.Source{Site: "example.org", SiteListingID: "1", URL: "https://example.org/1"}
	for _, want := range []int{1, 0} {
		if err = db.Queue(ctx, []listing.Source{src, src}, "sam"); err != nil {
			t.Fatal(err)
		}
		rows, err := db.Inbox(ctx)
		if err != nil || len(rows) != want {
			t.Fatal(rows, err)
		}
		if want == 1 {
			c := listing.Candidate{Source: src, Available: listing.Summer().Stay, Price: listing.Price{Rent: 12345}}
			if err = db.Add(ctx, c, "alex"); err != nil {
				t.Fatal(err)
			}
		}
	}
}

func TestDismissedLeadReplay(t *testing.T) {
	db, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := t.Context()
	src := listing.Source{Site: "example.org", SiteListingID: "1", URL: "https://example.org/1"}
	for _, want := range []int{1, 0} {
		n, err := db.Import(ctx, []listing.Source{src, src}, "Dot")
		if err != nil || n != want {
			t.Fatal(n, err)
		}
		rows, err := db.Inbox(ctx)
		if err != nil || len(rows) != want {
			t.Fatal(rows, err)
		}
		if want == 1 {
			if err := db.Dismiss(ctx, rows[0].ID); err != nil {
				t.Fatal(err)
			}
		}
	}
}
