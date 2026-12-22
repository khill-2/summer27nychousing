// Package landing uses the public API documented at https://www.hellolanding.com/api/public/tools.
package landing

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"summer27nychousing/internal/alerts"
	"summer27nychousing/internal/discovery"
	"summer27nychousing/internal/listing"
)

const origin = "https://www.hellolanding.com"

type apartment struct {
	Name, State, Currency, Address string
	Bedrooms                       int
	Latitude, Longitude            float64
	Link                           string  `json:"home_url"`
	Monthly                        bool    `json:"is_price_monthly"`
	Price                          float64 `json:"display_price_with_discount"`
	Media                          []struct{ URL string }
}

func (a apartment) hit(stay listing.Window) (discovery.Hit, bool) {
	u, err := url.Parse(a.Link)
	if err != nil || u.Scheme != "https" || u.Host != "www.hellolanding.com" || u.User != nil || !strings.HasPrefix(u.Path, "/homes/") || a.State != "NY" || !a.Monthly || a.Currency != "USD" {
		return discovery.Hit{}, false
	}
	source, ok := alerts.Source(a.Link)
	if !ok {
		return discovery.Hit{}, false
	}
	source.URL = a.Link // Keep provider-supplied stay dates in the outbound link.
	h := discovery.Hit{Title: a.Name, Home: listing.Candidate{
		Source: source,
		Price:  listing.Price{Rent: listing.Cents(math.Round(a.Price * 100))}, Available: stay,
		Beds: a.Bedrooms, Lat: a.Latitude, Lng: a.Longitude, Address: a.Address,
	}}
	for _, m := range a.Media {
		if strings.HasPrefix(m.URL, origin+"/rails/active_storage/") {
			h.PhotoURLs = append(h.PhotoURLs, m.URL)
		}
		if len(h.PhotoURLs) == 6 {
			break
		}
	}
	return h, true
}

func Search(ctx context.Context, client *http.Client, s listing.Settings) ([]discovery.Hit, int, bool, error) {
	q := url.Values{"market": {"new-york-ny"}, "check_in": {s.Stay.Start}, "check_out": {s.Stay.End}, "bedrooms": {strconv.Itoa(s.Bedrooms)}, "price_unit": {"per_month"}, "max_price": {strconv.Itoa(int(s.Budget / 100))}, "per_page": {"40"}}
	return discovery.Scan(ctx, "Landing", s, 3, func(page int) (discovery.Page, error) {
		q.Set("page", strconv.Itoa(page))
		data, err := discovery.Get(ctx, client, origin+"/api/public/search?"+q.Encode())
		if err != nil {
			return discovery.Page{}, err
		}
		var result struct {
			Homes []apartment
			Page  int
			Pages int `json:"total_pages"`
		}
		if json.Unmarshal(data, &result) != nil || result.Homes == nil || result.Page != page {
			return discovery.Page{}, errors.New("invalid landing results")
		}
		out := discovery.Page{More: page < result.Pages}
		for _, a := range result.Homes {
			if a.State != "" && a.State != "NY" {
				out.Location++
				continue
			}
			if h, ok := a.hit(s.Stay); ok && a.Price > 0 && a.Latitude != 0 && a.Longitude != 0 {
				out.Offers = append(out.Offers, h)
			} else {
				out.Invalid++
			}
		}
		return out, nil
	})
}
