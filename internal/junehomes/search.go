// Package junehomes reads public whole-apartment search pages. The index
// advertises an earliest move-in date, not a guaranteed lease through checkout.
package junehomes

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"golang.org/x/net/html"
	"summer27nychousing/internal/alerts"
	"summer27nychousing/internal/discovery"
	"summer27nychousing/internal/listing"
)

const path = "/residences/new-york-city-ny"

var available = regexp.MustCompile(`Apartment Available (?:now|from (\d{1,2}/\d{1,2}/\d{4}))\b`)
var bedrooms = regexp.MustCompile(`\b(\d+) Beds?\b`)

type apartment struct {
	Type             string `json:"@type"`
	Name, URL, Image string
	Geo              struct{ Latitude, Longitude float64 }
	Address          struct{ StreetAddress string }
	Offers           struct {
		Price                       json.Number
		PriceCurrency, Availability string
	}
}

func (a apartment) hit(cards map[string]string, stay listing.Window) (discovery.Hit, bool) {
	u, err := url.Parse(a.URL)
	if err != nil || u.Scheme != "https" || u.Host != "junehomes.com" || u.User != nil || !strings.HasPrefix(u.Path, path+"/") || !strings.HasSuffix(u.Path, "--a") {
		return discovery.Hit{}, false
	}
	text := cards[u.Path]
	start, beds := available.FindStringSubmatch(text), bedrooms.FindStringSubmatch(text)
	price, err := a.Offers.Price.Int64()
	if err != nil || price < 1 || price > 1000000 || a.Offers.PriceCurrency != "USD" || a.Offers.Availability != "https://schema.org/InStock" || start == nil || beds == nil {
		return discovery.Hit{}, false
	}
	if start[1] != "" {
		date, err := time.Parse("1/2/2006", start[1])
		if err != nil {
			return discovery.Hit{}, false
		}
		stay.Start = max(stay.Start, date.Format(time.DateOnly))
	}
	count, _ := strconv.Atoi(beds[1])
	source, ok := alerts.Source(a.URL)
	if !ok {
		return discovery.Hit{}, false
	}
	h := discovery.Hit{FromPrice: true, Title: a.Name, Home: listing.Candidate{
		Source: source,
		Price:  listing.Price{Rent: listing.Cents(price * 100)}, Beds: count, Available: stay,
		Lat: a.Geo.Latitude, Lng: a.Geo.Longitude, Address: a.Address.StreetAddress,
	}}
	if strings.HasPrefix(a.Image, "https://storage.googleapis.com/junehomes/media/") {
		h.PhotoURLs = []string{a.Image}
	}
	return h, true
}

func attr(n *html.Node, key string) string {
	for _, v := range n.Attr {
		if v.Key == key {
			return v.Val
		}
	}
	return ""
}

func parse(data []byte, stay listing.Window) ([]discovery.Hit, bool, error) {
	doc, err := html.Parse(bytes.NewReader(data))
	if err != nil {
		return nil, false, err
	}
	var apartments []apartment
	cards := map[string]string{}
	next := false
	for n := range doc.Descendants() {
		if n.Type != html.ElementNode {
			continue
		}
		switch n.Data {
		case "link":
			if attr(n, "rel") == "next" {
				next = true
			}
		case "script":
			var a apartment
			if attr(n, "type") == "application/ld+json" && n.FirstChild != nil && json.Unmarshal([]byte(n.FirstChild.Data), &a) == nil && a.Type == "Apartment" {
				apartments = append(apartments, a)
			}
		case "a":
			href := attr(n, "href")
			if !strings.HasSuffix(href, "--a") {
				continue
			}
			var words []string
			for child := range n.Descendants() {
				if child.Type == html.TextNode {
					words = append(words, strings.Fields(child.Data)...)
				}
			}
			cards[href] = strings.Join(words, " ")
		}
	}
	var hits []discovery.Hit
	for _, a := range apartments {
		if h, ok := a.hit(cards, stay); ok {
			hits = append(hits, h)
		}
	}
	if len(hits) == 0 {
		return nil, false, errors.New("no readable June Homes apartment cards")
	}
	return hits, next, nil
}

func Search(ctx context.Context, client *http.Client, s listing.Settings) ([]discovery.Hit, int, bool, error) {
	base := "https://junehomes.com" + path + "?areas=manhattan&bedrooms=" + strconv.Itoa(s.Bedrooms) + "&hometype=entire_apartment"
	accept := discovery.Screen(s)
	var hits []discovery.Hit
	checked := 0
	for page := 1; page <= 5; page++ {
		endpoint := base
		if page > 1 {
			endpoint += "&page=" + strconv.Itoa(page)
		}
		data, err := discovery.Get(ctx, client, endpoint)
		if err != nil {
			return nil, checked, false, err
		}
		homes, next, err := parse(data, s.Stay)
		if err != nil {
			return nil, checked, false, err
		}
		checked += len(homes)
		for _, h := range homes {
			if accept(h.Home) {
				hits = append(hits, h)
			}
		}
		if !next {
			return hits, checked, false, nil
		}
	}
	return hits, checked, true, nil
}
