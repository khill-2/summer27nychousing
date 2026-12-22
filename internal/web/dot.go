package web

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"summer27nychousing/internal/alerts"
	"summer27nychousing/internal/listing"
)

// Only signed-in roommates can issue or revoke the shared write-only key.
func (s *server) dotKey(w http.ResponseWriter, r *http.Request) {
	if s.user(r) == "" {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	var digest []byte
	key := ""
	switch r.PostForm.Get("operation") {
	case "rotate":
		key = rand.Text() + rand.Text()
		h := sha256.Sum256([]byte(key))
		digest = h[:]
	case "revoke":
	default:
		http.Error(w, "Unknown action", http.StatusBadRequest)
		return
	}
	if err := s.db.SaveState(r.Context(), "dot-key", digest); err != nil {
		failure(w, err)
		return
	}
	if key == "" {
		http.Redirect(w, r, "/?inbox=open#inbox", http.StatusSeeOther)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	fmt.Fprintf(w, "Copy this write-only key into the agent’s private Bearer authentication field. It is shown once. Use Back to return to your dashboard.\n\n%s\n", key)
}

func (s *server) submit(w http.ResponseWriter, r *http.Request) {
	token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	var digest []byte
	if ok && len(token) >= 32 {
		if err := s.db.State(r.Context(), "dot-key", &digest); err != nil {
			failure(w, err)
			return
		}
	}
	h := sha256.Sum256([]byte(token))
	if subtle.ConstantTimeCompare(h[:], digest) != 1 {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	var body struct {
		Links []string `json:"links"`
	}
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	if d.Decode(&body) != nil || d.Decode(new(any)) != io.EOF || len(body.Links) < 1 || len(body.Links) > 50 {
		http.Error(w, "Provide 1 to 50 direct links", http.StatusBadRequest)
		return
	}
	var sources []listing.Source
	for _, raw := range body.Links {
		link := alerts.Direct(raw)
		src, err := parseSource(link)
		if err != nil || len(link) > 2048 {
			http.Error(w, "Unsupported listing link", http.StatusUnprocessableEntity)
			return
		}
		sources = append(sources, src)
	}
	n, err := s.db.Import(r.Context(), sources, "Dot")
	if err != nil {
		failure(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]int{"accepted": n, "duplicates": len(sources) - n})
}
