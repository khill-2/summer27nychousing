package web

import (
	"crypto/sha256"
	"net/http/httptest"
	"strings"
	"summer27nychousing/internal/store"
	"testing"
)

func TestSubmit(t *testing.T) {
	db, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	s := server{db: db}
	token := strings.Repeat("a", 48)
	hash := sha256.Sum256([]byte(token))
	if err = db.SaveState(t.Context(), "dot-key", hash[:]); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		key, body string
		want      int
		contains  string
	}{
		{"", `{}`, 401, "Unauthorized"},
		{token, `{"links":["https://airbnb.com/rooms/1","https://bad.example/"]}`, 422, "Unsupported"},
		{token, `{"links":["https://airbnb.com/rooms/1?tracking=1"]}`, 200, `"accepted":1`},
		{token, `{"links":["https://airbnb.com/rooms/1"]}`, 200, `"duplicates":1`},
	} {
		r := httptest.NewRequest("POST", "/api/leads", strings.NewReader(tc.body))
		r.Header.Set("Authorization", "Bearer "+tc.key)
		w := httptest.NewRecorder()
		s.submit(w, r)
		if w.Code != tc.want || !strings.Contains(w.Body.String(), tc.contains) {
			t.Fatal(w.Code, w.Body.String())
		}
	}
}
