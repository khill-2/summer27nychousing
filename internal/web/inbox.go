package web

import (
	"encoding/json"
	"net/http"
	"strconv"

	"summer27nychousing/internal/alerts"
	"summer27nychousing/internal/listing"
)

func (s *server) inbox(w http.ResponseWriter, r *http.Request) {
	user := s.user(r)
	jsonResponse := r.Header.Get("Accept") == "application/json"
	if user == "" {
		if jsonResponse {
			http.Error(w, "Sign in to the tracker", http.StatusUnauthorized)
			return
		}
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	var err error
	if raw := r.PostForm.Get("dismiss"); raw != "" {
		id, bad := strconv.ParseInt(raw, 10, 64)
		if bad != nil {
			http.Error(w, "Invalid lead", 400)
			return
		}
		err = s.db.Dismiss(r.Context(), id)
	} else {
		links := alerts.SharedLinks(r.PostForm.Get("links"))
		if len(links) == 0 || len(links) > 50 {
			http.Error(w, "Paste 1 to 50 listing links.", http.StatusUnprocessableEntity)
			return
		}
		var sources []listing.Source
		for _, link := range links {
			source, bad := parseSource(link)
			if bad != nil {
				http.Error(w, "Paste only direct listing links, one per line.", http.StatusUnprocessableEntity)
				return
			}
			sources = append(sources, source)
		}
		var added int
		added, err = s.db.Import(r.Context(), sources, user)
		if err == nil && jsonResponse {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]int{"added": added, "skipped": len(sources) - added})
			return
		}
	}
	if err != nil {
		failure(w, err)
		return
	}
	http.Redirect(w, r, "/?inbox=open#inbox", http.StatusSeeOther)
}

func (s *server) importMail(w http.ResponseWriter, r *http.Request) {
	user := s.user(r)
	if user == "" {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	parts, err := r.MultipartReader()
	if err != nil {
		http.Error(w, "Expected a saved email", http.StatusBadRequest)
		return
	}
	part, err := parts.NextPart()
	if err != nil || part.FormName() != "message" {
		http.Error(w, "Choose a saved email", http.StatusBadRequest)
		return
	}
	links, err := alerts.Extract(part)
	if err != nil || len(links) == 0 {
		http.Error(w, "No supported direct links found. Use an .eml file under 2 MiB or paste listing links in the inbox.", http.StatusUnprocessableEntity)
		return
	}
	var sources []listing.Source
	for _, link := range links {
		if source, err := parseSource(link); err == nil {
			sources = append(sources, source)
		}
	}
	if err = s.db.Queue(r.Context(), sources, user); err != nil {
		failure(w, err)
		return
	}
	http.Redirect(w, r, "/?inbox=open#inbox", http.StatusSeeOther)
}
