package ohana

import (
	"context"
	"io"
	"net/http"
	"strings"
	"summer27nychousing/internal/demo"
	"testing"
)

type transport func(*http.Request) (*http.Response, error)

func (f transport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func TestDailySearch(t *testing.T) {
	s := demo.Settings()
	n := 0
	client := &http.Client{Transport: transport(func(r *http.Request) (*http.Response, error) {
		n++
		b, _ := io.ReadAll(r.Body)
		if strings.Contains(string(b), s.Offices[0].Name) || strings.Contains(string(b), s.Offices[1].Name) || !strings.Contains(string(b), "2027-05-22") || !strings.Contains(string(b), "2027-08-23") || !strings.Contains(string(b), `"north":40.775`) {
			t.Fatal(string(b))
		}
		data := `{"result":{"structuredContent":{"results":[]}}}`
		if n == 1 {
			data = `{"result":{"structuredContent":{"nextCursor":"more","results":[{"url":"https://liveohana.ai/listing/abc?utm_medium=test","placeType":"entire_home","bedrooms":2,"monthlyPrice":{"amount":4900,"currency":"USD"},"approximateLocation":{"latitude":40.7402,"longitude":-73.9988},"availability":{"availableFrom":"2027-05-22"}},{}]}}}`
		}
		if n == 3 {
			data = `{"error":{}}`
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(data))}, nil
	})}
	hits, total, partial, err := Search(t.Context(), client, s)
	if err != nil || total != 2 || len(hits) != 1 || partial || hits[0].Home.URL != "https://liveohana.ai/listing/abc" || n != 2 {
		t.Fatal(hits, total, partial, err)
	}
	if _, _, _, err = Search(context.Background(), client, s); err == nil {
		t.Fatal("silent failure")
	}
}

func TestCorridor(t *testing.T) {
	for _, tc := range []struct {
		lat, lng float64
		want     bool
	}{
		{40.707, -74.011, true}, {40.757, -73.985, true}, {40.768, -73.983, true}, {40.769, -73.963, false}, {40.792, -73.971, false},
	} {
		if inCorridor(tc.lat, tc.lng) != tc.want {
			t.Errorf("unexpected search boundary for %v", tc)
		}
	}
}
