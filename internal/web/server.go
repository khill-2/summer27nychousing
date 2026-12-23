package web

import (
	"bytes"
	"errors"
	"fmt"
	"html/template"
	"log/slog"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"time"

	"summer27nychousing/internal/demo"
	"summer27nychousing/internal/discovery"
	"summer27nychousing/internal/listing"
	"summer27nychousing/internal/store"
	assets "summer27nychousing/web"
)

type server struct {
	guestRows []listing.Listing
	sample    bool
	*auth
	db       *store.Store
	settings listing.Settings
	page     *template.Template
}
type priceAlert struct {
	Saved listing.Listing
	Offer discovery.Hit
}
type view struct {
	Advertised       []store.AdvertisedRent
	Drops            []priceAlert
	Guest            bool
	Stipend          Stipend
	Account, Changed bool
	Sample           bool
	Leads            []store.Lead
	Daily            report
	Discoveries      []listing.Listing
	Examples         []listing.Listing
	Compare          []listing.Listing
	listing.Settings
	User, Error  string
	Form, Filter url.Values
	Total        int
	Rows         []listing.Listing
	Editing      int64
	Quotes       []store.Quote
}

func age(added time.Time) string {
	hours := int(time.Since(added).Hours())
	if hours < 1 {
		return "just now"
	}
	if hours < 24 {
		return fmt.Sprintf("%dh ago", hours)
	}
	return fmt.Sprintf("%dd ago", hours/24)
}

func New(db *store.Store, settings listing.Settings, users map[string]string, secure bool) (http.Handler, error) {
	return newServer(db, settings, users, secure, false)
}
func newServer(db *store.Store, settings listing.Settings, users map[string]string, secure, sample bool) (http.Handler, error) {
	if settings.Months < 1 || settings.Stay.Nights() == 0 {
		return nil, errors.New("invalid search window")
	}
	a, err := newAuth(db, users, secure)
	if err != nil {
		return nil, err
	}
	page, err := template.New("tracker.html").Funcs(template.FuncMap{"age": age, "shortDate": shortDate, "money": money}).ParseFS(assets.Files, "*.html")
	if err != nil {
		return nil, err
	}
	s := server{sample: sample, auth: a, db: db, settings: settings, page: page}
	mux := http.NewServeMux()
	for _, file := range []string{"citi.png", "datadog.png", "style.css", "location.js", "inbox.js", "map.js", "photos.js", "districts.json"} {
		mux.HandleFunc("GET /"+file, func(w http.ResponseWriter, r *http.Request) { http.ServeFileFS(w, r, assets.Files, file) })
	}
	s.guestRows = demo.Homes()
	mux.HandleFunc("GET /NYC-Housing.zip", extension)
	mux.HandleFunc("GET /examples/{id}", s.photos)
	if !sample {
		mux.HandleFunc("GET /photos/{id}", s.photos)
		mux.HandleFunc("GET /password", s.password)
		mux.HandleFunc("POST /password", s.password)
		mux.HandleFunc("GET /login", func(w http.ResponseWriter, r *http.Request) {
			dest := "/"
			if r.URL.Query().Get("changed") == "1" {
				dest = "/?changed=1"
			}
			http.Redirect(w, r, dest, http.StatusSeeOther)
		})
		mux.HandleFunc("POST /login", func(w http.ResponseWriter, r *http.Request) {
			if !a.allowLogin(r, time.Now()) {
				w.Header().Set("Retry-After", "60")
				s.guest(w, r, http.StatusTooManyRequests, "Too many sign-in attempts. Try again in a minute.")
				return
			}
			if !a.login(w, r) {
				s.guest(w, r, http.StatusUnauthorized, "Incorrect username or password.")
				return
			}
			http.Redirect(w, r, "/", http.StatusSeeOther)
		})
		mux.HandleFunc("GET /api/cron/daily", s.daily)
		mux.HandleFunc("POST /api/leads", s.submit)
		mux.HandleFunc("POST /dot-key", s.dotKey)
		mux.HandleFunc("GET /dot.json", func(w http.ResponseWriter, r *http.Request) { http.ServeFileFS(w, r, assets.Files, "dot.json") })
		mux.HandleFunc("POST /alerts", s.importMail)
		mux.HandleFunc("POST /inbox", s.inbox)
		mux.HandleFunc("POST /settings", s.saveSettings)
		mux.HandleFunc("POST /stipend", s.saveStipend)
		mux.HandleFunc("POST /logout", a.logout)

		mux.HandleFunc("POST /listings", s.listings)
		mux.HandleFunc("POST /listings/{id}", s.listings)
	}
	mux.HandleFunc("GET /{$}", s.listings)
	protected := http.NewCrossOriginProtection().Handler(mux)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; connect-src 'self' https://geosearch.planninglabs.nyc https://tile.openstreetmap.org; img-src 'self' "+imageHosts+" data: blob: https://tile.openstreetmap.org; worker-src 'self' blob:; script-src 'self' https://cdn.jsdelivr.net/npm/maplibre-gl@5.6.1/dist/maplibre-gl.js; style-src 'self' 'unsafe-inline' https://cdn.jsdelivr.net/npm/maplibre-gl@5.6.1/dist/maplibre-gl.css; frame-ancestors 'none'; form-action 'self'; base-uri 'none'")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		limit := int64(32 << 10)
		if r.URL.Path == "/alerts" {
			limit += 2 << 20
		}
		r.Body = http.MaxBytesReader(w, r.Body, limit)
		if r.Method == "POST" && r.ParseForm() != nil {
			http.Error(w, "Invalid or oversized form", 400)
			return
		}
		protected.ServeHTTP(w, r)
	}), nil
}

func (s *server) listings(w http.ResponseWriter, r *http.Request) {
	v := view{User: s.user(r), Settings: s.settings}
	if s.sample {
		v.Sample = true
		v.Filter = r.URL.Query()
		s.results(w, 200, v, s.guestRows)
		return
	}
	if v.User == "" {
		if r.Method == http.MethodGet || r.Method == http.MethodHead {
			s.guest(w, r, http.StatusOK, "")
			return
		}
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	settings, err := s.db.Settings(r.Context(), s.settings)
	if err != nil {
		failure(w, err)
		return
	}
	v.Settings = settings
	v.Stipend.Rate = 4135
	if err := s.db.State(r.Context(), "stipend/"+v.User, &v.Stipend); err != nil {
		failure(w, err)
		return
	}
	if v.Stipend.MonthlyPay > 0 {
		v.Examples = s.guestRows
	}
	status := 200
	if r.Method == "POST" {
		err := s.change(r, v.User, settings)
		switch {
		case err == nil:
			if r.PostForm.Has("link") && r.URL.Query().Get("commute") == "review" {
				http.Redirect(w, r, "/", http.StatusSeeOther)
				return
			}
			http.Redirect(w, r, (&url.URL{Path: "/", RawQuery: r.URL.Query().Encode()}).String(), http.StatusSeeOther)
			return
		case errors.Is(err, store.ErrDuplicate):
			status, v.Error = 409, "This listing is already saved."
		case errors.Is(err, store.ErrConflict):
			status, v.Error = 409, "Listing changed. Review the latest decision below."
		default:
			var bad invalidForm
			if !errors.As(err, &bad) {
				failure(w, err)
				return
			}
			status, v.Error = 422, bad.Error()
			if r.PostForm.Has("link") {
				v.Form = r.PostForm
			}
		}
	}
	rows, err := s.db.List(r.Context())
	if err != nil {
		failure(w, err)
		return
	}
	v.Leads, err = s.db.Inbox(r.Context())
	if err != nil {
		failure(w, err)
		return
	}
	v.Filter = r.URL.Query()
	if err := s.db.State(r.Context(), "daily", &v.Daily); err != nil {
		failure(w, err)
		return
	}
	v.dailyHomes()
	for i, l := range rows {
		for _, h := range v.Daily.Hits {
			if l.Site == h.Home.Site && l.SiteListingID == h.Home.SiteListingID {
				rows[i].PhotoURLs = h.PhotoURLs
				if !v.Daily.Stale(l.Site) && l.Status != listing.Gone && h.Home.Rent > 0 && l.Rent-h.Home.Rent >= discovery.DropThreshold {
					v.Drops = append(v.Drops, priceAlert{l, h})
				}
				break
			}
		}
	}
	if raw := v.Filter.Get("lead"); raw != "" {
		v.Filter.Del("lead")
		for _, lead := range v.Leads {
			if strconv.FormatInt(lead.ID, 10) == raw {
				v.Advertised, err = s.db.AdvertisedHistory(r.Context(), lead.Site, lead.SourceID)
				if err != nil {
					failure(w, err)
					return
				}
				v.Form = url.Values{"link": {lead.URL}}
				// Rows queued before snapshot storage may only have the last report.
				if lead.Snapshot == nil {
					for _, h := range v.Daily.Hits {
						if h.Home.Site == lead.Site && h.Home.SiteListingID == lead.SourceID {
							lead.Snapshot = &h
							break
						}
					}
				}
				if h := lead.Snapshot; h != nil {
					v.Form.Set("address", h.Home.Address)
					v.Form.Set("rent", h.Home.Rent.String()[1:])
					v.Form.Set("beds", strconv.Itoa(h.Home.Beds))
					v.Form.Set("neighborhood", h.Home.Neighborhood)
					v.Form.Set("start", max(h.Home.Available.Start, v.Stay.Start))
					if h.Home.Site == "junehomes.com" {
						v.Form.Set("end", "")
					} else {
						v.Form.Set("end", min(h.Home.Available.End, v.Stay.End))
					}
				}
				break
			}
		}
	}
	if raw := v.Filter.Get("edit"); raw != "" {
		v.Filter.Del("edit")
		for _, l := range rows {
			if strconv.FormatInt(l.ID, 10) == raw {
				v.Advertised, err = s.db.AdvertisedHistory(r.Context(), l.Site, l.SiteListingID)
				if err != nil {
					failure(w, err)
					return
				}
				v.Editing = l.ID
				v.Form = editValues(l)
				v.Quotes, err = s.db.History(r.Context(), l.ID)
				if err != nil {
					failure(w, err)
					return
				}
				break
			}
		}
	}
	if status == 422 && r.PostForm.Get("action") == "Edit" {
		v.Editing, _ = strconv.ParseInt(r.PathValue("id"), 10, 64)
	}
	s.results(w, status, v, rows)
}

func (s *server) guest(w http.ResponseWriter, r *http.Request, status int, message string) {
	f := r.URL.Query()
	v := view{Guest: true, Sample: true, Settings: demo.Settings(), Filter: f, Error: message, Changed: f.Get("changed") == "1"}
	s.results(w, status, v, s.guestRows)
}

func (s *server) results(w http.ResponseWriter, status int, v view, rows []listing.Listing) {
	v.Total = len(rows)
	v.Rows = search(rows, v.Filter, v.Settings)
	for _, l := range v.Rows {
		if slices.Contains(v.Filter["home"], strconv.FormatInt(l.ID, 10)) {
			v.Compare = append(v.Compare, l)
		}
	}
	s.render(w, status, v)
}

type invalidForm string

func (e invalidForm) Error() string { return string(e) }

func (s *server) change(r *http.Request, user string, settings listing.Settings) error {
	action := r.PostForm.Get("action")
	var id, rev int64

	if raw := r.PathValue("id"); raw != "" {
		var e1, e2 error
		id, e1 = strconv.ParseInt(raw, 10, 64)
		rev, e2 = strconv.ParseInt(r.PostForm.Get("revision"), 10, 64)
		if e1 != nil || e2 != nil || id <= 0 {
			return store.ErrConflict
		}
		if action == "Shortlist" || action == "Contacted" {
			rows, err := s.db.List(r.Context())
			if err != nil {
				return err
			}
			i := slices.IndexFunc(rows, func(l listing.Listing) bool { return l.ID == id })
			if i < 0 || !rows[i].JourneysTo(settings.Plans()).Fits() {
				return invalidForm("Check the commute limits for both offices.")
			}
		}
		if action != "Edit" {
			return s.db.Act(r.Context(), id, rev, user, action)
		}
	}
	c, err := candidate(r.PostForm)
	if err != nil {
		return err
	}
	trips := c.JourneysTo(settings.Plans())
	if trips.Pending() {
		return invalidForm("Check both office pins and the apartment location. No route found.")
	}
	if !trips.Fits() {
		return invalidForm(fmt.Sprintf("Commute too long. %s · %s (max 25), %s · %s (max 20).", settings.Offices[0].Name, trips.First, settings.Offices[1].Name, trips.Second))
	}
	if id != 0 {
		return s.db.Update(r.Context(), id, rev, c, user)
	}
	return s.db.Add(r.Context(), c, user)
}

func (s *server) render(w http.ResponseWriter, status int, v view) {
	var buf bytes.Buffer
	if err := s.page.Execute(&buf, v); err != nil {
		failure(w, err)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	buf.WriteTo(w)
}
func failure(w http.ResponseWriter, err error) {
	slog.Error("request failed", "error", err)
	http.Error(w, "Unable to complete request", 500)
}

func (v view) ListingURL(id int64) string {
	path := "/listings"
	if id != 0 {
		path += "/" + strconv.FormatInt(id, 10)
	}
	return (&url.URL{Path: path, RawQuery: v.Filter.Encode()}).String()
}

func (v view) EditURL(id int64) string {
	q := v.Filter.Encode()
	if q != "" {
		q += "&"
	}
	return (&url.URL{Path: "/", RawQuery: q + "edit=" + strconv.FormatInt(id, 10), Fragment: "editor"}).String()
}
