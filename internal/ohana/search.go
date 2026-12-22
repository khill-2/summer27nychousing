// Package ohana reads public, approximate listings through Ohana's MCP search.
package ohana

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"math"
	"net/http"
	"strings"
	"summer27nychousing/internal/alerts"
	"summer27nychousing/internal/listing"
)

type Home struct {
	PhotoURLs                           []string
	Title, URL, Neighborhood, PlaceType string
	Bedrooms                            float64
	ApproximateLocation                 struct{ Latitude, Longitude float64 }
	MonthlyPrice                        struct {
		Amount      float64
		Currency    string
		IsFromPrice bool
	}
	Availability struct{ AvailableFrom, AvailableUntil string }
}

type Hit struct {
	PhotoURLs []string
	Title     string
	Home      listing.Candidate
}

// The Midtown edge follows the street grid roughly along 59th Street.
// The separate commute screen rejects points outside Manhattan.
func inCorridor(lat, lng float64) bool {
	return lat >= 40.699 && lat <= 40.7645-0.42*(lng+73.973)
}

func (h Home) match(s listing.Settings) (Hit, bool) {
	link := alerts.Direct(h.URL)
	if !strings.HasPrefix(link, "https://liveohana.ai/listing/") || h.PlaceType != "entire_home" || h.Bedrooms < float64(s.Bedrooms) || h.MonthlyPrice.Currency != "USD" || h.MonthlyPrice.Amount <= 0 || h.MonthlyPrice.Amount > float64(s.Budget)/100 {
		return Hit{}, false
	}
	c := listing.Candidate{
		Source:       listing.Source{URL: link, Site: "liveohana.ai", SiteListingID: strings.TrimPrefix(link, "https://liveohana.ai")},
		Neighborhood: h.Neighborhood, Beds: int(h.Bedrooms),
		Price: listing.Price{Rent: listing.Cents(math.Round(h.MonthlyPrice.Amount * 100))},
		Lat:   h.ApproximateLocation.Latitude, Lng: h.ApproximateLocation.Longitude,
		Available: listing.Window{Start: h.Availability.AvailableFrom, End: h.Availability.AvailableUntil},
	}
	if c.Available.End == "" {
		c.Available.End = s.Stay.End
	}
	if !inCorridor(c.Lat, c.Lng) || c.Available.Nights() == 0 || s.Stay.Fit(c.Available) == "No fit" {
		return Hit{}, false
	}
	return Hit{Title: h.Title, Home: c, PhotoURLs: h.PhotoURLs[:min(len(h.PhotoURLs), 6)]}, true
}

type page struct {
	Results    []Home
	NextCursor string
}

func fetch(ctx context.Context, client *http.Client, args map[string]any) (page, error) {
	body, err := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/call", "params": map[string]any{"name": "search_listings", "arguments": args}})
	if err != nil {
		return page{}, err
	}
	req, err := http.NewRequestWithContext(ctx, "POST", "https://liveohana.ai/mcp", bytes.NewReader(body))
	if err != nil {
		return page{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	res, err := client.Do(req)
	if err != nil {
		return page{}, err
	}
	defer res.Body.Close()
	var envelope struct {
		Result struct {
			IsError           bool
			StructuredContent page
		}
	}
	err = json.NewDecoder(io.LimitReader(res.Body, 4<<20)).Decode(&envelope)
	p := envelope.Result.StructuredContent
	if res.StatusCode != 200 || err != nil || envelope.Result.IsError || p.Results == nil {
		return page{}, errors.New("search unavailable from Ohana")
	}
	return p, nil
}

// Search sends a fixed borough envelope. Both private destinations stay local.
func Search(ctx context.Context, client *http.Client, s listing.Settings) (hits []Hit, checked int, limited bool, err error) {
	args := map[string]any{
		"bounds": map[string]float64{"north": 40.775, "south": 40.699, "west": -74.022, "east": -73.95},
		"moveIn": s.Stay.Start, "moveOut": s.Stay.End, "minBedrooms": max(1, s.Bedrooms),
		"placeType": "entire_home", "maxMonthlyPrice": s.Budget / 100, "pageSize": 24,
	}
	plans := s.Plans()
	for range 5 {
		p, e := fetch(ctx, client, args)
		if e != nil {
			return nil, checked, false, e
		}
		for _, home := range p.Results {
			checked++
			if hit, ok := home.match(s); ok && hit.Home.JourneysTo(plans).Fits() {
				hits = append(hits, hit)
			}
		}
		if p.NextCursor == "" {
			return hits, checked, false, nil
		}
		args["cursor"] = p.NextCursor
	}
	return hits, checked, true, nil
}
