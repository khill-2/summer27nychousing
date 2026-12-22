package web

import (
	"net/http/httptest"
	"testing"
	"time"
)

func TestThrottle(t *testing.T) {
	a := auth{attempts: map[string]attempts{}}
	r := httptest.NewRequest("POST", "/login", nil)
	now := time.Now()
	for range 10 {
		if !a.allowLogin(r, now) {
			t.Fatal("limited early")
		}
	}
	r.Header.Set("X-Forwarded-For", "192.0.2.4")
	if a.allowLogin(r, now) {
		t.Fatal("missing limit")
	}
	if !a.allowLogin(r, now.Add(time.Minute)) {
		t.Fatal("did not expire")
	}
}
