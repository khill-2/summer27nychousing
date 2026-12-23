package web

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"summer27nychousing/internal/demo"
	"summer27nychousing/internal/store"
)

func TestInboxReceipts(t *testing.T) {
	db, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	users, err := demo.Seed(db)
	if err != nil {
		t.Fatal(err)
	}
	h, err := New(db, demo.Settings(), users, false)
	if err != nil {
		t.Fatal(err)
	}
	var cookie *http.Cookie
	post := func(path string, form url.Values) *httptest.ResponseRecorder {
		req := httptest.NewRequest("POST", path, strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("Accept", "application/json")
		if cookie != nil {
			req.AddCookie(cookie)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		return w
	}
	links := url.Values{"links": {"https://www.airbnb.com/rooms/123\nhttps://www.airbnb.com/rooms/456"}}
	if w := post("/inbox", links); w.Code != 401 {
		t.Fatal(w.Code)
	}
	cookie = post("/login", url.Values{"user": {"Alex"}, "password": {"demo"}}).Result().Cookies()[0]
	for _, want := range []string{`{"added":2,"skipped":0}`, `{"added":0,"skipped":2}`} {
		w := post("/inbox", links)
		if w.Code != 200 || strings.TrimSpace(w.Body.String()) != want {
			t.Fatal(w.Code, w.Body.String())
		}
	}
}
