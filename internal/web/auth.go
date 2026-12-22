package web

import (
	"crypto/rand"
	"errors"
	"net"
	"net/http"
	"sync"
	"time"

	"golang.org/x/crypto/bcrypt"
)

type session struct {
	user    string
	expires time.Time
}
type attempts struct {
	count int
	until time.Time
}

type auth struct {
	attempts map[string]attempts
	fallback string
	users    map[string]string
	secure   bool
	mu       sync.Mutex
	sessions map[string]session
}

func newAuth(users map[string]string, secure bool) (*auth, error) {
	if len(users) != 2 {
		return nil, errors.New("configure two distinct users")
	}
	var fallback string
	for user, hash := range users {
		fallback = hash
		if _, err := bcrypt.Cost([]byte(hash)); user == "" || err != nil {
			return nil, errors.New("each user needs a name and bcrypt hash")
		}
	}
	return &auth{fallback: fallback, attempts: make(map[string]attempts), users: users, secure: secure, sessions: make(map[string]session)}, nil
}

func (a *auth) login(w http.ResponseWriter, r *http.Request) bool {
	name := r.PostFormValue("user")
	hash, ok := a.users[name]
	if !ok {
		hash = a.fallback
	}
	password := r.PostFormValue("password")
	if len(password) > 72 || bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) != nil || !ok {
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
	if old, err := r.Cookie("session"); err == nil {
		delete(a.sessions, old.Value)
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

// Count attempts before bcrypt. Never trust client supplied forwarding headers.
func (a *auth) allowLogin(r *http.Request, now time.Time) bool {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	for key, v := range a.attempts {
		if !now.Before(v.until) {
			delete(a.attempts, key)
		}
	}
	v, ok := a.attempts[host]
	if !ok {
		if len(a.attempts) >= 4096 {
			return false
		}
		v.until = now.Add(time.Minute)
	}
	if v.count >= 10 {
		return false
	}
	v.count++
	a.attempts[host] = v
	return true
}
