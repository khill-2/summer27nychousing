package web

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"net/http"
	"os"
	"time"

	"summer27nychousing/internal/discovery"
	"summer27nychousing/internal/listing"
	"summer27nychousing/internal/ohana"
)

type report struct {
	Attempt, Success string
	Checked, Added   int
	Limited, Failed  bool
	Hits             []discovery.Hit
}

func bearer(r *http.Request, secret string) bool {
	return len(secret) >= 32 && subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte("Bearer "+secret)) == 1
}

func (s *server) daily(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" || !bearer(r, os.Getenv("CRON_SECRET")) {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	ctx := r.Context()
	var d report
	if err := s.db.State(ctx, "daily", &d); err != nil {
		failure(w, err)
		return
	}
	settings, err := s.db.Settings(ctx, s.settings)
	if err != nil {
		failure(w, err)
		return
	}
	if !settings.Offices[0].Manhattan() || !settings.Offices[1].Manhattan() {
		http.Error(w, "Set both offices", http.StatusConflict)
		return
	}
	d.Attempt = time.Now().UTC().Format("Jan 2, 15:04 UTC")
	deadline, cancel := context.WithTimeout(ctx, 22*time.Second)
	defer cancel()
	hits, checked, limited, err := ohana.Search(deadline, http.DefaultClient, settings)
	d.Failed = err != nil
	if !d.Failed {
		sources := make([]listing.Source, len(hits))
		for i, h := range hits {
			sources[i] = h.Home.Source
		}
		added, e := s.db.Import(ctx, sources, "Ohana")
		if e != nil {
			failure(w, e)
			return
		}
		d.Success, d.Hits, d.Checked, d.Added, d.Limited = d.Attempt, hits, checked, added, limited
	}
	if err := s.db.SaveState(ctx, "daily", d); err != nil {
		failure(w, err)
		return
	}
	if d.Failed {
		http.Error(w, "Daily source unavailable", http.StatusBadGateway)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{"checked": checked, "eligible": len(hits), "added": d.Added, "limited": limited})
}

// Only show current, pending leads. Recheck after either person edits settings.
func (v *view) dailyHomes() {
	pending := map[string]int64{}
	for _, l := range v.Leads {
		pending[l.URL] = l.ID
	}
	var homes []listing.Listing
	for _, hit := range v.Daily.Hits {
		if id := pending[hit.Home.URL]; id != 0 {
			h := listing.Listing{Candidate: hit.Home, ID: id, Status: listing.Active}
			h.Note = hit.Title
			h.PhotoURLs = hit.PhotoURLs
			homes = append(homes, h)
			delete(pending, hit.Home.URL)
		}
	}
	if len(homes) == 0 || v.Filter.Get("commute") == "review" {
		return
	}
	for _, h := range search(homes, v.Filter, v.Settings) {
		if h.Rent <= v.Budget && h.Beds >= v.Bedrooms && v.Stay.Fit(h.Available) != "No fit" {
			v.Discoveries = append(v.Discoveries, h)
		}
	}
}
