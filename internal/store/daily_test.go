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

func TestLeadSurvivesEmptyRunAndReturnsAfterDrop(t *testing.T) {
	db, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := t.Context()
	run := func(rent listing.Cents, want int) {
		t.Helper()
		d := discovery.Report{Sources: []discovery.SourceStatus{{Name: "Ohana", Site: "liveohana.ai"}}}
		if rent > 0 {
			d.Hits = []discovery.Hit{{Title: "Loft", FromPrice: true, PhotoURLs: []string{"cover"}, Home: listing.Candidate{Lat: 40.72, Source: listing.Source{Site: "liveohana.ai", SiteListingID: "/listing/1", URL: "https://liveohana.ai/listing/1"}, Price: listing.Price{Rent: rent}}}}
		}
		saved, e := db.SaveDaily(ctx, d)
		if e != nil || saved.Added != want {
			t.Fatal(rent, saved, e)
		}
	}
	run(510000, 1)
	run(0, 0)
	rows, err := db.Inbox(ctx)
	if err != nil || len(rows) != 1 || rows[0].Snapshot.Title != "Loft" || rows[0].Snapshot.PhotoURLs[0] != "cover" || rows[0].Snapshot.Home.Lat != 40.72 {
		t.Fatal(rows, err)
	}
	if err = db.Dismiss(ctx, rows[0].ID); err != nil {
		t.Fatal(err)
	}
	run(505000, 0)
	if rows, e := db.Inbox(ctx); e != nil || len(rows) != 0 {
		t.Fatal(rows, e)
	}
	run(500000, 1)
	run(500000, 0)
	rows, err = db.Inbox(ctx)
	if err != nil || len(rows) != 1 || rows[0].Snapshot.Home.Rent != 500000 || rows[0].Previous != 500000 {
		t.Fatal(rows, err)
	}
	var count int
	if err = db.db.QueryRow("SELECT COUNT(*) FROM lead_prices").Scan(&count); err != nil || count != 4 {
		t.Fatal(count, err)
	}
}
