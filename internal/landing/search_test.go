package landing

import (
	"io"
	"net/http"
	"strings"
	"summer27nychousing/internal/demo"
	"testing"
)

type transport func(*http.Request) (*http.Response, error)

func (f transport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func TestAPI(t *testing.T) {
	s := demo.Settings()
	client := &http.Client{Transport: transport(func(r *http.Request) (*http.Response, error) {
		q := r.URL.Query()
		if q.Get("check_in") != s.Stay.Start || q.Get("check_out") != s.Stay.End || q.Get("price_unit") != "per_month" || q.Get("max_price") != "5400" {
			t.Fatal(q)
		}
		data := `{"page":1,"total_pages":1,"homes":[{"name":"Test","state":"NY","bedrooms":2,"latitude":40.7402,"longitude":-73.9988,"currency":"USD","home_url":"https://www.hellolanding.com/homes/test?startDate=2027-05-22","display_price_with_discount":4999.55,"is_price_monthly":true},{"state":"NJ"}]}`
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(data))}, nil
	})}
	hits, count, _, err := Search(t.Context(), client, s)
	if err != nil || len(hits) != 1 || count != 2 || hits[0].Home.Rent != 499955 || hits[0].Home.SiteListingID != "/homes/test" {
		t.Fatal(err, hits, count)
	}
}
