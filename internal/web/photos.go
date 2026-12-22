package web

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"golang.org/x/net/html"
	"summer27nychousing/internal/alerts"
)

// Fetch public listing metadata only. Never visit a submitted image URL on
// the server or follow redirects off the approved listing paths.
var previewClient = &http.Client{
	Timeout:       6 * time.Second,
	CheckRedirect: func(_ *http.Request, _ []*http.Request) error { return http.ErrUseLastResponse },
}

const imageHosts = "https://www.hellolanding.com/rails/active_storage/ https://storage.googleapis.com/junehomes/media/ https://hjsrrftfsytjozubsqop.supabase.co https://liveohana.ai https://a0.muscache.com https://*.zillowstatic.com https://*.streeteasy.com https://*.leasebreak.com https://*.listingsproject.com https://*.furnishedfinder.com"

func (s *server) photos(w http.ResponseWriter, r *http.Request) {
	rows := s.guestRows
	if strings.HasPrefix(r.URL.Path, "/photos/") {
		if s.user(r) == "" {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
		var err error
		rows, err = s.db.List(r.Context())
		if err != nil {
			failure(w, err)
			return
		}
	} else {
		w.Header().Set("Cache-Control", "public, max-age=900, s-maxage=3600")
	}
	for _, row := range rows {
		if strconv.FormatInt(row.ID, 10) == r.PathValue("id") {
			links := preview(r.Context(), row.URL)
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(links)
			return
		}
	}
	http.NotFound(w, r)
}

func preview(ctx context.Context, raw string) []string {
	link := alerts.Direct(raw)
	// Only Ohana supports fetching listing metadata here. Other sources
	// use images supplied with their search results.
	if link == "" {
		return nil
	}
	req, err := http.NewRequestWithContext(ctx, "GET", link, nil)
	if err != nil {
		return nil
	}
	if strings.TrimPrefix(req.URL.Host, "www.") != "liveohana.ai" {
		return nil
	}
	req.Header.Set("Accept", "text/html")
	resp, err := previewClient.Do(req)
	if err != nil {
		return nil
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 || !strings.HasPrefix(resp.Header.Get("Content-Type"), "text/html") {
		return nil
	}
	return photoLinks(io.LimitReader(resp.Body, 1<<20), req.URL)
}

func photoLinks(body io.Reader, base *url.URL) []string {
	z := html.NewTokenizer(body)
	var images, meta []string
	for {
		kind := z.Next()
		if kind == html.ErrorToken {
			break
		}
		if kind != html.StartTagToken && kind != html.SelfClosingTagToken {
			continue
		}
		t := z.Token()
		if t.Data != "script" && t.Data != "meta" {
			continue
		}
		attrs := map[string]string{}
		for _, a := range t.Attr {
			attrs[a.Key] = a.Val
		}
		if t.Data == "script" && attrs["type"] == "application/ld+json" && z.Next() == html.TextToken {
			var offer struct{ ItemOffered struct{ Image []string } }
			if json.Unmarshal(z.Text(), &offer) == nil {
				images = append(images, offer.ItemOffered.Image...)
			}
		}
		switch strings.ToLower(attrs["property"] + attrs["name"]) {
		case "og:image", "twitter:image", "og:image:secure_url":
			meta = append(meta, attrs["content"])
		}
	}
	if len(images) == 0 {
		images = meta
	}
	links := []string{}
	seen := map[string]bool{}
	for _, src := range images {
		u, err := base.Parse(src)
		if err != nil || u.Scheme != "https" || u.User != nil || u.Port() != "" || seen[u.String()] {
			continue
		}
		for _, origin := range strings.Fields(imageHosts) {
			host := strings.TrimPrefix(origin, "https://")
			if u.Host == host || strings.HasPrefix(host, "*.") && strings.HasSuffix(u.Host, host[1:]) {
				links = append(links, u.String())
				seen[u.String()] = true
				break
			}
		}
		if len(links) >= 6 {
			break
		}
	}
	return links
}
