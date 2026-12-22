package web

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"summer27nychousing/internal/demo"
	"summer27nychousing/internal/discovery"
	"summer27nychousing/internal/listing"
	"summer27nychousing/internal/store"
)

func TestDailyDashboard(t *testing.T) {
	db, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	users, err := demo.Seed(db)
	if err != nil {
		t.Fatal(err)
	}
	h, err := New(db, demo.Settings(), users, false)
	if err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/api/cron/daily", nil))
	if w.Code != 401 {
		t.Fatal(w.Code)
	}
	src := listing.Source{Site: "liveohana.ai", SiteListingID: "/listing/test", URL: "https://liveohana.ai/listing/test"}
	c := listing.Candidate{Source: src, Available: demo.Settings().Stay, Lat: 40.7402, Lng: -73.9988, Beds: 2, Price: listing.Price{Rent: 420000}}
	if err = db.Queue(t.Context(), []listing.Source{src}, "Ohana"); err != nil {
		t.Fatal(err)
	}
	d := report{Success: "yesterday", Failed: true, Hits: []discovery.Hit{{Home: c, Title: "Test lead"}}}
	if err = db.SaveState(t.Context(), "daily", d); err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequest("POST", "/login", strings.NewReader("user=Alex&password=demo"))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w = httptest.NewRecorder()
	h.ServeHTTP(w, r)
	cookie := w.Result().Cookies()[0]
	for _, test := range []struct {
		private bool
		path    string
		visible bool
	}{{false, "/", false}, {true, "/", true}, {true, "/?stage=Shortlist", false}, {true, "/?q=missing", false}} {
		r = httptest.NewRequest("GET", test.path, nil)
		if test.private {
			r.AddCookie(cookie)
		}
		w = httptest.NewRecorder()
		h.ServeHTTP(w, r)
		body := w.Body.String()
		if w.Code != 200 || strings.Contains(body, `id="lead-1"`) != test.visible || strings.Contains(body, "Check failed") != test.private || strings.Count(body, "data-office=") != 2 {
			t.Fatalf("dashboard mismatch %+v %d", test, w.Code)
		}
	}
	ctx := t.Context()
	d.Failed = false
	d.Sources = []discovery.SourceStatus{{Name: "Ohana", Site: c.Site}}
	d.Hits[0].FromPrice = true
	if _, err = db.SaveDaily(ctx, d); err != nil {
		t.Fatal(err)
	}
	check := func(path string, want string) {
		t.Helper()
		req := httptest.NewRequest("GET", path, nil)
		req.AddCookie(cookie)
		out := httptest.NewRecorder()
		h.ServeHTTP(out, req)
		if out.Code != 200 || !strings.Contains(out.Body.String(), want) {
			t.Fatalf("missing %q on %s, code %d", want, path, out.Code)
		}
	}
	check("/", "From $4,200")
	if _, err = db.SaveDaily(ctx, report{}); err != nil {
		t.Fatal(err)
	}
	check("/?lead=1", "Advertised rent")
	check("/?lead=1", `name="rent" value="4200.00"`)
	c.Rent = 440000
	if err = db.Add(ctx, c, "Alex"); err != nil {
		t.Fatal(err)
	}
	if _, err = db.SaveDaily(ctx, d); err != nil {
		t.Fatal(err)
	}
	check("/", "Lower advertised rent")
	check("/", "Saved $4,400")

}

func TestPartialSearchAndReplay(t *testing.T) {
	db, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	s := server{db: db}
	old := report{Success: "yesterday", Hits: []discovery.Hit{{Home: listing.Candidate{Source: listing.Source{Site: "liveohana.ai"}}}}}
	providers := []provider{
		{"Ohana", "liveohana.ai", func(context.Context, *http.Client, listing.Settings) ([]discovery.Hit, int, bool, error) {
			return nil, 0, false, context.DeadlineExceeded
		}},
		{"Landing", "hellolanding.com", func(context.Context, *http.Client, listing.Settings) ([]discovery.Hit, int, bool, error) {
			src := listing.Source{Site: "hellolanding.com", SiteListingID: "/homes/1", URL: "https://www.hellolanding.com/homes/1"}
			return []discovery.Hit{{Home: listing.Candidate{Source: src}}}, 23, true, nil
		}},
	}
	for _, added := range []int{1, 0} {
		d, err := s.check(t.Context(), demo.Settings(), old, providers)
		if err != nil || d.Failed || !d.Stale("liveohana.ai") || d.Sources[0].Success != "yesterday" || d.Added != added || d.Checked != 23 || len(d.Hits) != 2 || !d.Limited {
			t.Fatal(d, err)
		}
		old = d
	}
}
