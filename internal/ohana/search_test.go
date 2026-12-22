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
		if strings.Contains(string(b), s.Offices[0].Name) || strings.Contains(string(b), s.Offices[1].Name) || !strings.Contains(string(b), "2027-05-22") || !strings.Contains(string(b), "2027-08-21") || !strings.Contains(string(b), `"north":40.775`) {
			t.Fatal(string(b))
		}
		data := `{"result":{"structuredContent":{"results":[]}}}`
		if n == 1 {
			data = `{"result":{"structuredContent":{"nextCursor":"more","results":[{"url":"https://liveohana.ai/listing/abc?utm_medium=test","placeType":"entire_home","bedrooms":2,"monthlyPrice":{"amount":4900,"currency":"USD"},"approximateLocation":{"latitude":40.7402,"longitude":-73.9988},"availability":{"availableFrom":"2027-05-22"}},{}]}}}`
		}
		if n >= 3 {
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

func TestFailedPageAndSchemaChange(t *testing.T) {
	const first = `{"result":{"structuredContent":{"nextCursor":"more","results":[{"url":"https://liveohana.ai/listing/unit","placeType":"entire_home","bedrooms":2,"monthlyPrice":{"amount":4900,"currency":"USD","isFromPrice":true},"approximateLocation":{"latitude":40.7402,"longitude":-73.9988},"availability":{"availableFrom":"2027-05-22"}}]}}}`
	for _, tc := range []struct {
		name      string
		first     string
		recover   bool
		wantCalls int
		wantErr   bool
	}{
		{"failed second page", first, false, 3, false},
		{"retry succeeds", first, true, 3, false},
		{"renamed fields", `{"result":{"structuredContent":{"results":[{"renamed":1}]}}}`, false, 2, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			client := &http.Client{Transport: transport(func(r *http.Request) (*http.Response, error) {
				calls++
				data, status := tc.first, 200
				if calls > 1 && !tc.wantErr {
					body, _ := io.ReadAll(r.Body)
					if !strings.Contains(string(body), `"cursor":"more"`) {
						t.Fatal(string(body))
					}
					status = 503
					if calls == 3 && tc.recover {
						status = 200
						data = `{"result":{"structuredContent":{"results":[]}}}`
					}
				}
				return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(data))}, nil
			})}
			hits, n, partial, err := Search(t.Context(), client, demo.Settings())
			if (err != nil) != tc.wantErr || calls != tc.wantCalls {
				t.Fatal(err, calls)
			}
			if !tc.wantErr && (len(hits) != 1 || !hits[0].FromPrice || n != 1 || partial == tc.recover) {
				t.Fatal(hits, n, partial)
			}
		})
	}
}
