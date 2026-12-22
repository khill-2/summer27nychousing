package web

import (
	"net/http"
	"time"

	"golang.org/x/crypto/bcrypt"
)

func (s *server) password(w http.ResponseWriter, r *http.Request) {
	user := s.user(r)
	if user == "" {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	page := func(status int, message string) { s.render(w, status, view{User: user, Account: true, Error: message}) }
	if r.Method == http.MethodGet || r.Method == http.MethodHead {
		page(http.StatusOK, "")
		return
	}
	if !s.allowLogin(r, time.Now()) {
		page(http.StatusTooManyRequests, "Too many attempts. Try again in a minute.")
		return
	}
	f := r.PostForm
	current, next := f.Get("current"), f.Get("next")
	if len(next) < 12 || len(next) > 72 || next == current || next != f.Get("confirm") {
		page(http.StatusUnprocessableEntity, "Enter a different password of 12–72 bytes twice.")
		return
	}
	hash, err := s.db.Credentials(r.Context(), user, s.users[user])
	if err != nil {
		failure(w, err)
		return
	}
	if len(current) > 72 || bcrypt.CompareHashAndPassword([]byte(hash), []byte(current)) != nil {
		page(http.StatusForbidden, "Current password is incorrect.")
		return
	}
	updated, err := bcrypt.GenerateFromPassword([]byte(next), 12)
	if err != nil {
		failure(w, err)
		return
	}
	if err = s.db.ChangePassword(r.Context(), user, hash, string(updated)); err != nil {
		failure(w, err)
		return
	}
	http.SetCookie(w, s.cookie("", time.Unix(1, 0)))
	http.Redirect(w, r, "/login?changed=1", http.StatusSeeOther)
}
