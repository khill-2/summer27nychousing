package web

import (
	"net/http"
	"strconv"
	"strings"

	"summer27nychousing/internal/listing"
)

func (s *server) inbox(w http.ResponseWriter, r *http.Request) {
	user := s.user(r)
	if user == "" {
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
		links := strings.Fields(r.PostForm.Get("links"))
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
		err = s.db.Queue(r.Context(), sources, user)
	}
	if err != nil {
		failure(w, err)
		return
	}
	http.Redirect(w, r, "/?inbox=open#inbox", http.StatusSeeOther)
}
