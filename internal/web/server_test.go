package web

import (
	"crypto/rand"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"

	"golang.org/x/crypto/bcrypt"
	"summer27nychousing/internal/demo"
	"summer27nychousing/internal/discovery"
	"summer27nychousing/internal/listing"
	"summer27nychousing/internal/store"
)

func TestSharedSearch(t *testing.T) {
	db, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	sharedSearch(t, db)
}

func TestPostgresSearch(t *testing.T) {
	raw := os.Getenv("TEST_POSTGRES")
	if raw == "" {
		t.Skip("set TEST_POSTGRES to a disposable Postgres URL")
	}
	admin, err := sql.Open("pgx", raw)
	if err != nil {
		t.Fatal(err)
	}
	defer admin.Close()
	schema := "test_" + strings.ToLower(rand.Text())
	if _, err = admin.Exec("CREATE SCHEMA " + schema); err != nil {
		t.Fatal(err)
	}
	defer admin.Exec("DROP SCHEMA " + schema + " CASCADE")
	uri, err := url.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	query := uri.Query()
	query.Set("search_path", schema)
	uri.RawQuery = query.Encode()
	db, err := store.OpenPostgres(uri.String())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	sharedSearch(t, db)
	ctx := t.Context()
	c := listing.Candidate{Source: listing.Source{Site: "liveohana.ai", SiteListingID: "/listing/pg", URL: "https://liveohana.ai/listing/pg"}, Price: listing.Price{Rent: 500000}}
	d := report{Sources: []discovery.SourceStatus{{Name: "Ohana", Site: c.Site}}, Hits: []discovery.Hit{{Home: c}}}
	for _, rent := range []listing.Cents{500000, 490000} {
		d.Hits[0].Home.Rent = rent
		saved, err := db.SaveDaily(ctx, d)
		if err != nil || saved.Added != 1 {
			t.Fatal(err, saved)
		}
		leads, err := db.Inbox(ctx)
		if err != nil || len(leads) == 0 || leads[0].Snapshot == nil || leads[0].Snapshot.Home.Rent != rent {
			t.Fatal(err, leads)
		}
		if err = db.Dismiss(ctx, leads[0].ID); err != nil {
			t.Fatal(err)
		}
	}

}

func sharedSearch(t *testing.T, db *store.Store) {
	hash, err := bcrypt.GenerateFromPassword([]byte("test"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	settings := demo.Settings()
	settings.Offices[0].Name = "Private HQ"
	h, err := New(db, settings, map[string]string{"alex": string(hash), "sam": string(hash)}, false)
	if err != nil {
		t.Fatal(err)
	}
	request := func(cookie *http.Cookie, path string, f url.Values, want int) *httptest.ResponseRecorder {
		t.Helper()
		method := "GET"
		if f != nil {
			method = "POST"
		}
		req := httptest.NewRequest(method, path, strings.NewReader(f.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		if cookie != nil {
			req.AddCookie(cookie)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if w.Code != want {
			t.Fatalf("%s got %d want %d: %s", path, w.Code, want, w.Body.String())
		}
		return w
	}
	guest := func(cookie *http.Cookie) {
		t.Helper()
		page := request(cookie, "/?edit=1&lead=1", nil, 200).Body.String()
		if strings.Contains(page, "Private HQ") || !strings.Contains(page, "Sample listings") || !strings.Contains(page, "Greenwich Village") || strings.Contains(page, "&lt;script&gt;") || strings.Contains(page, "Sign out") || strings.Contains(page, "example.org") || !strings.Contains(page, "https://liveohana.ai/listing/") || strings.Contains(page, "Office A") {
			t.Fatal("guest page must contain only sample data")
		}
	}
	guest(nil)
	request(nil, "/login", nil, 303)
	request(nil, "/login", url.Values{"user": {"alex"}, "password": {"wrong"}}, 401)
	login := func(name string) *http.Cookie {
		return request(nil, "/login", url.Values{"user": {name}, "password": {"test"}}, 303).Result().Cookies()[0]
	}
	alex, sam := login("alex"), login("sam")
	stipend := url.Values{"pay": {"4500"}, "gross": {"1234.56"}, "rate": {"41.35"}}
	request(nil, "/stipend", stipend, 401)
	request(alex, "/stipend", stipend, 303)
	for _, cookie := range []*http.Cookie{alex, sam, nil} {
		if strings.Contains(request(cookie, "/", nil, 200).Body.String(), "1234.56") != (cookie == alex) {
			t.Fatal("personal stipend isolation")
		}
	}
	request(alex, "/", nil, 200)
	form := url.Values{"address": {"Test"}, "located": {"Test"}, "lat": {"40.7402"}, "lng": {"-73.9988"}, "link": {"https://example.org/1"}, "beds": {"2"}, "neighborhood": {"Chelsea"}, "rent": {"5100.001"}, "utilities": {"100"}, "cleaning": {"200"}, "fees": {"400"}, "start": {"2027-06-01"}, "end": {"2027-08-23"}, "note": {"<script>"}}
	request(alex, "/listings", form, 422)
	form.Set("rent", "5100")
	for _, pair := range [][2]string{{"", ""}, {"40.69", "-73.99"}, {"40.723", "-73.98"}} {
		form.Set("lat", pair[0])
		form.Set("lng", pair[1])
		request(alex, "/listings", form, 422)
	}
	form.Set("lat", "40.7402")
	form.Set("lng", "-73.9988")
	request(alex, "/listings", form, 303)
	form.Set("link", "https://www.example.org/1/?utm_source=search")
	request(sam, "/listings", form, 409)
	form.Set("link", "https://example.org/2")
	request(sam, "/listings", form, 303)
	request(sam, "/listings/1", url.Values{"revision": {"0"}, "action": {"Pass"}}, 303)
	page := request(alex, "/", nil, 200).Body.String()
	if !strings.Contains(page, "$2,041.36 left/mo") || strings.Contains(request(sam, "/", nil, 200).Body.String(), "left/mo") {
		t.Fatal("private monthly balances")
	}
	for _, want := range []string{`href="https://example.org/1"`, "$5,400", "10 nights uncovered", "Added by alex", "Added by sam", "Pass by sam", "&lt;script&gt;"} {
		if !strings.Contains(page, want) {
			t.Errorf("missing %q", want)
		}
	}
	request(alex, "/listings/1", url.Values{"revision": {"1"}, "action": {"Undo"}}, 303)
	request(sam, "/settings", url.Values{"0name": {"Private HQ"}, "0address": {"A"}, "0located": {"A"}, "0lat": {"40.7506"}, "0lng": {"-73.9935"}, "1name": {"B"}, "1address": {"B"}, "1located": {"B"}, "1lat": {"40.735"}, "1lng": {"-73.9905"}, "bedrooms": {"2"}, "months": {"3"}, "budget": {"5600"}, "start": {"2027-05-22"}, "end": {"2027-08-23"}}, 303)
	request(sam, "/inbox", url.Values{"links": {"https://example.org/3\nhttps://example.org/3"}}, 303)
	page = request(alex, "/?home=1&home=2&q=Chelsea", nil, 200).Body.String()
	for _, want := range []string{"Left after rent / mo", "$5,600", "Inbox · 1", "$2700.00", "$16200.00", `action="/listings/1?home=1&amp;home=2&amp;q=Chelsea"`} {
		if !strings.Contains(page, want) {
			t.Errorf("missing %q", want)
		}
	}
	form.Set("action", "Edit")
	form.Set("revision", "2")
	form.Set("rent", "4800")
	request(sam, "/listings/1", form, 303)
	page = request(alex, "/?edit=1", nil, 200).Body.String()
	for _, want := range []string{"Price history", "$5100.00", "$5400.00"} {
		if !strings.Contains(page, want) {
			t.Errorf("missing %q", want)
		}
	}
	req := httptest.NewRequest("POST", "/logout", nil)
	req.AddCookie(alex)
	req.Header.Set("Origin", "https://elsewhere.example")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != 403 {
		t.Fatal("cross-origin POST allowed")
	}
	second := login("alex")
	request(nil, "/password", nil, 303)
	request(alex, "/password", nil, 200)
	password := url.Values{"current": {"wrong"}, "next": {"new password value"}, "confirm": {"new password value"}}
	request(alex, "/password", password, 403)
	password.Set("current", "test")
	password.Set("confirm", "mismatch")
	request(alex, "/password", password, 422)
	password.Set("confirm", password.Get("next"))
	request(alex, "/password", password, 303)
	guest(second)
	guest(alex)
	request(nil, "/login", url.Values{"user": {"alex"}, "password": {"test"}}, 401)
	alex = request(nil, "/login", url.Values{"user": {"alex"}, "password": {password.Get("next")}}, 303).Result().Cookies()[0]
	request(alex, "/", nil, 200)
	request(alex, "/logout", url.Values{}, 303)
	guest(alex)
	request(sam, "/", nil, 200)
}

func TestIsolatedSample(t *testing.T) {
	h, closeDB, err := Sample()
	if err != nil {
		t.Fatal(err)
	}
	defer closeDB()
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/", nil))
	if w.Code != 200 || !strings.Contains(w.Body.String(), "Greenwich Village") || strings.Contains(w.Body.String(), `method="post"`) {
		t.Fatal("invalid sample page", w.Code)
	}
	for _, path := range []string{"/login", "/password", "/settings", "/alerts", "/listings", "/listings/1", "/inbox", "/"} {
		w = httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("POST", path, nil))
		if w.Code < 400 {
			t.Errorf("sample accepts POST to %s", path)
		}
	}
}
