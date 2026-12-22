package web

import (
	"crypto/rand"
	"errors"
	"net/http"
	"sync"
	"time"

	"golang.org/x/crypto/bcrypt"
)

type session struct {
	user    string
	expires time.Time
}
type auth struct {
	users    map[string]string
	secure   bool
	mu       sync.Mutex
	sessions map[string]session
}

func newAuth(users map[string]string, secure bool) (*auth, error) {
	if len(users) != 2 {
		return nil, errors.New("configure two distinct users")
	}
	for user, hash := range users {
		if _, err := bcrypt.Cost([]byte(hash)); user == "" || err != nil {
			return nil, errors.New("each user needs a name and bcrypt hash")
		}
	}
	return &auth{users: users, secure: secure, sessions: make(map[string]session)}, nil
}

func (a *auth) login(w http.ResponseWriter, r *http.Request) bool {
	name := r.PostFormValue("user")
	hash, ok := a.users[name]
	if !ok || bcrypt.CompareHashAndPassword([]byte(hash), []byte(r.PostFormValue("password"))) != nil {
		return false
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	now := time.Now()
	for k, v := range a.sessions {
		if now.After(v.expires) {
			delete(a.sessions, k)
		}
	}
	token := rand.Text()
	expires := now.Add(12 * time.Hour)
	a.sessions[token] = session{name, expires}
	http.SetCookie(w, a.cookie(token, expires))
	return true
}

func (a *auth) cookie(token string, expires time.Time) *http.Cookie {
	return &http.Cookie{Name: "session", Value: token, Path: "/", Expires: expires, HttpOnly: true, Secure: a.secure, SameSite: http.SameSiteLaxMode}
}

func (a *auth) user(r *http.Request) string {
	c, err := r.Cookie("session")
	if err != nil {
		return ""
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	s := a.sessions[c.Value]
	if time.Now().After(s.expires) {
		return ""
	}
	return s.user
}

func (a *auth) logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie("session"); err == nil {
		a.mu.Lock()
		delete(a.sessions, c.Value)
		a.mu.Unlock()
	}
	http.SetCookie(w, a.cookie("", time.Unix(1, 0)))
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}
