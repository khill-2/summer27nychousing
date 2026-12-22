package web

import (
	"crypto/rand"
	"errors"
	"net"
	"net/http"
	"summer27nychousing/internal/store"
	"sync"
	"time"

	"golang.org/x/crypto/bcrypt"
)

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
	db       *store.Store
}

func newAuth(db *store.Store, users map[string]string, secure bool) (*auth, error) {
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
	return &auth{fallback: fallback, attempts: make(map[string]attempts), users: users, secure: secure, db: db}, nil
}

func (a *auth) login(w http.ResponseWriter, r *http.Request) bool {
	name := r.PostFormValue("user")
	hash, ok := a.users[name]
	if !ok {
		hash = a.fallback
	} else {
		var err error
		hash, err = a.db.Credentials(r.Context(), name, hash)
		if err != nil {
			return false
		}
	}
	password := r.PostFormValue("password")
	if len(password) > 72 || bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) != nil || !ok {
		return false
	}
	var previous string
	if old, err := r.Cookie("session"); err == nil {
		previous = old.Value
	}
	token := rand.Text()
	expires := time.Now().Add(12 * time.Hour)
	if err := a.db.StartSession(r.Context(), previous, token, name, hash, expires); err != nil {
		return false
	}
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
	user, err := a.db.SessionUser(r.Context(), c.Value)
	if _, ok := a.users[user]; !ok || err != nil {
		return ""
	}
	return user
}

func (a *auth) logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie("session"); err == nil {
		if err := a.db.EndSession(r.Context(), c.Value); err != nil {
			failure(w, err)
			return
		}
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
