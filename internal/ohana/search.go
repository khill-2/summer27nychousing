// Package ohana reads public, approximate listings through Ohana's MCP search.
package ohana

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"summer27nychousing/internal/alerts"
	"summer27nychousing/internal/discovery"
	"summer27nychousing/internal/listing"
	"time"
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

func (h Home) match(s listing.Settings) (discovery.Hit, bool) {
	src, ok := alerts.Source(h.URL)
	if !ok || src.Site != "liveohana.ai" || h.PlaceType == "" || h.Bedrooms <= 0 || h.ApproximateLocation.Latitude == 0 || h.ApproximateLocation.Longitude == 0 || h.MonthlyPrice.Currency != "USD" || h.MonthlyPrice.Amount <= 0 || h.MonthlyPrice.Amount > 1e9 {
		return discovery.Hit{}, false
	}
	if _, err := time.Parse(time.DateOnly, h.Availability.AvailableFrom); err != nil {
		return discovery.Hit{}, false
	}
	if h.Availability.AvailableUntil != "" {
		if _, err := time.Parse(time.DateOnly, h.Availability.AvailableUntil); err != nil {
			return discovery.Hit{}, false
		}
	}
	c := listing.Candidate{
		Source:       src,
		Neighborhood: h.Neighborhood, Beds: int(h.Bedrooms),
		Price: listing.Price{Rent: listing.Cents(math.Round(h.MonthlyPrice.Amount * 100))},
		Lat:   h.ApproximateLocation.Latitude, Lng: h.ApproximateLocation.Longitude,
		Available: listing.Window{Start: h.Availability.AvailableFrom, End: h.Availability.AvailableUntil},
	}
	if c.Available.End == "" {
		c.Available.End = s.Stay.End
	}
	return discovery.Hit{FromPrice: h.MonthlyPrice.IsFromPrice, Title: h.Title, Home: c, PhotoURLs: h.PhotoURLs[:min(len(h.PhotoURLs), 6)]}, true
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
	if res.StatusCode != http.StatusOK {
		return page{}, fmt.Errorf("provider returned HTTP %d", res.StatusCode)
	}
	var envelope struct {
		Result struct {
			IsError           bool
			StructuredContent page
		}
	}
	err = json.NewDecoder(io.LimitReader(res.Body, 4<<20)).Decode(&envelope)
	p := envelope.Result.StructuredContent
	if err != nil {
		return page{}, fmt.Errorf("decode Ohana page: %w", err)
	}
	if envelope.Result.IsError || p.Results == nil {
		return page{}, errors.New("search unavailable from Ohana")
	}
	return p, nil
}

// Search sends a fixed borough envelope. Both private destinations stay local.
func Search(ctx context.Context, client *http.Client, s listing.Settings) (hits []discovery.Hit, checked int, limited bool, err error) {
	args := map[string]any{
		"bounds": map[string]float64{"north": 40.775, "south": 40.699, "west": -74.022, "east": -73.95},
		"moveIn": s.Stay.Start, "moveOut": s.Stay.End, "minBedrooms": max(1, s.Bedrooms),
		"placeType": "entire_home", "maxMonthlyPrice": s.Budget / 100, "pageSize": 24,
	}
	return discovery.Scan(ctx, "Ohana", s, 10, func(_ int) (discovery.Page, error) {
		p, err := fetch(ctx, client, args)
		if err != nil {
			return discovery.Page{}, err
		}
		out := discovery.Page{More: p.NextCursor != ""}
		for _, home := range p.Results {
			if home.PlaceType != "" && home.PlaceType != "entire_home" || home.Bedrooms != math.Trunc(home.Bedrooms) {
				out.Bedrooms++
				continue
			}
			if hit, ok := home.match(s); ok {
				out.Offers = append(out.Offers, hit)
			} else {
				out.Invalid++
			}
		}
		if out.More && len(out.Offers)+out.Bedrooms > 0 {
			args["cursor"] = p.NextCursor
		}
		return out, nil
	})
}
