package store

import (
	"summer27nychousing/internal/discovery"
	"summer27nychousing/internal/listing"
	"testing"
)

func TestDailyRollback(t *testing.T) {
	db, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := t.Context()
	if _, err = db.db.ExecContext(ctx, "CREATE TRIGGER reject_daily BEFORE INSERT ON settings BEGIN SELECT RAISE(ABORT,'simulate write failure'); END"); err != nil {
		t.Fatal(err)
	}
	d := discovery.Report{Sources: []discovery.SourceStatus{{Name: "Landing", Site: "hellolanding.com"}}, Hits: []discovery.Hit{{Home: listing.Candidate{Source: listing.Source{Site: "hellolanding.com", SiteListingID: "/homes/a", URL: "https://www.hellolanding.com/homes/a"}}}}}
	if _, err = db.SaveDaily(ctx, d); err == nil {
		t.Fatal("expected report failure")
	}
	if rows, err := db.Inbox(ctx); err != nil || len(rows) != 0 {
		t.Fatal("partial import", rows, err)
	}
	if _, err = db.db.ExecContext(ctx, "DROP TRIGGER reject_daily"); err != nil {
		t.Fatal(err)
	}
	if _, err = db.SaveDaily(ctx, d); err != nil {
		t.Fatal(err)
	}
	var saved discovery.Report
	if err = db.State(ctx, "daily", &saved); err != nil || saved.Added != 1 || saved.Sources[0].Added != 1 {
		t.Fatal(saved, err)
	}
}
