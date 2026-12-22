package web

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"net/http"
	"os"
	"sync"
	"time"

	"summer27nychousing/internal/discovery"
	"summer27nychousing/internal/junehomes"
	"summer27nychousing/internal/landing"
	"summer27nychousing/internal/listing"
	"summer27nychousing/internal/ohana"
)

type provider struct {
	name, site string
	search     discovery.Search
}
type sourceStatus struct {
	Name, Site, Success      string
	Checked, Eligible, Added int
	Limited, Failed          bool
}
type report struct {
	Sources          []sourceStatus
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
	d, err = s.check(ctx, settings, d, []provider{
		{"Ohana", "liveohana.ai", ohana.Search},
		{"Landing", "hellolanding.com", landing.Search},
		{"June Homes", "junehomes.com", junehomes.Search},
	})
	if err != nil {
		failure(w, err)
		return
	}
	if err := s.db.SaveState(ctx, "daily", d); err != nil {
		failure(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if d.Failed {
		w.WriteHeader(http.StatusBadGateway)
	}
	json.NewEncoder(w).Encode(map[string]any{"checked": d.Checked, "added": d.Added, "limited": d.Limited, "sources": d.Sources})
}

// Search independently within one deadline, then serialize database writes.
// A failed provider retains only its own previous leads and last success.
func (s *server) check(ctx context.Context, settings listing.Settings, old report, providers []provider) (report, error) {
	d := report{Attempt: time.Now().UTC().Format("Jan 2, 15:04 UTC"), Failed: true}
	deadline, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	type result struct {
		sourceStatus
		hits []discovery.Hit
	}
	results := make([]result, len(providers))
	var wg sync.WaitGroup
	for i, p := range providers {
		wg.Go(func() {
			hits, n, limited, err := p.search(deadline, http.DefaultClient, settings)
			results[i] = result{sourceStatus{Name: p.name, Site: p.site, Checked: n, Limited: limited, Failed: err != nil}, hits}
		})
	}
	wg.Wait()
	for _, r := range results {
		if r.Failed {
			if len(old.Sources) == 0 && r.Site == "liveohana.ai" {
				r.Success = old.Success
			}
			for _, prev := range old.Sources {
				if prev.Site == r.Site {
					r.Success = prev.Success
				}
			}
			for _, h := range old.Hits {
				if h.Home.Site == r.Site {
					d.Hits = append(d.Hits, h)
				}
			}
		} else {
			sources := make([]listing.Source, len(r.hits))
			for i, h := range r.hits {
				sources[i] = h.Home.Source
			}
			added, err := s.db.Import(ctx, sources, r.Name)
			if err != nil {
				return report{}, err
			}
			r.Added, r.Eligible, r.Success = added, len(r.hits), d.Attempt
			d.Failed = false
			d.Success = d.Attempt
			d.Checked += r.Checked
			d.Added += added
			d.Limited = d.Limited || r.Limited
			d.Hits = append(d.Hits, r.hits...)
		}
		d.Sources = append(d.Sources, r.sourceStatus)
	}
	return d, nil
}

func (d report) Stale(site string) bool {
	for _, p := range d.Sources {
		if site == p.Site {
			return p.Failed
		}
	}
	return d.Failed
}

// Only show current, pending leads. Recheck after either person edits settings.
func (v *view) dailyHomes() {
	pending := map[[2]string]int64{}
	for _, l := range v.Leads {
		pending[[2]string{l.Site, l.SourceID}] = l.ID
	}
	var homes []listing.Listing
	for _, hit := range v.Daily.Hits {
		if hit.Home.Site == "junehomes.com" && v.Filter.Get("fit") != "" {
			continue
		}
		key := [2]string{hit.Home.Site, hit.Home.SiteListingID}
		if id := pending[key]; id != 0 {
			h := listing.Listing{Candidate: hit.Home, ID: id, Status: listing.Active}
			h.Note = hit.Title
			h.PhotoURLs = hit.PhotoURLs
			homes = append(homes, h)
			delete(pending, key)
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
