package web

import (
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"summer27nychousing/internal/alerts"
	"summer27nychousing/internal/commute"
	"summer27nychousing/internal/listing"
)

var dollars = regexp.MustCompile(`^[0-9]{1,7}(\.[0-9]{1,2})?$`)

func amount(value string) (listing.Cents, error) {
	if value == "" {
		return 0, nil
	}
	if !dollars.MatchString(value) {
		return 0, invalidForm("Enter dollar amounts with up to two decimal places.")
	}
	whole, fraction, _ := strings.Cut(value, ".")
	n, err := strconv.ParseInt(whole+(fraction + "00")[:2], 10, 64)
	return listing.Cents(n), err
}

func parseSource(link string) (listing.Source, error) {
	var c listing.Source
	u, err := url.Parse(strings.TrimSpace(link))
	if err != nil || u.Hostname() == "" || u.User != nil || (u.Scheme != "https" && u.Scheme != "http") {
		return c, invalidForm("Enter a valid HTTP or HTTPS listing link.")
	}
	if direct := alerts.Direct(u.String()); direct != "" {
		u, _ = url.Parse(direct)
	}
	c.URL = u.String()
	c.Site = strings.TrimPrefix(strings.ToLower(u.Host), "www.")
	q := u.Query()
	for k := range q {
		if strings.HasPrefix(k, "utm_") || k == "fbclid" || k == "gclid" {
			q.Del(k)
		}
	}
	c.SiteListingID = strings.TrimRight(u.EscapedPath(), "/")
	if query := q.Encode(); query != "" {
		c.SiteListingID += "?" + query
	}
	if c.Site == "airbnb.com" && strings.HasPrefix(u.Path, "/rooms/") {
		c.SiteListingID = strings.Split(strings.TrimPrefix(u.Path, "/rooms/"), "/")[0]
	}
	if c.SiteListingID == "" {
		return c, invalidForm("Use a specific listing link.")
	}
	return c, nil
}
func candidate(f url.Values) (listing.Candidate, error) {
	var c listing.Candidate
	source, err := parseSource(f.Get("link"))
	if err != nil {
		return c, err
	}
	c.Source = source
	c.Neighborhood = strings.TrimSpace(f.Get("neighborhood"))
	c.Address = strings.TrimSpace(f.Get("address"))
	point, err := pin(f, "")
	if err != nil {
		return c, err
	}
	c.Lat, c.Lng = point.Lat, point.Lng
	c.Note = strings.TrimSpace(f.Get("note"))
	c.Beds, err = strconv.Atoi(f.Get("beds"))
	if err != nil || c.Beds < 0 || c.Beds > 99 || c.Neighborhood == "" {
		return c, invalidForm("Enter a neighborhood and 0–99 bedrooms.")
	}
	c.Available = listing.Window{Start: f.Get("start"), End: f.Get("end")}
	if c.Available.Nights() == 0 {
		return c, invalidForm("Check-out must follow check-in.")
	}
	for key, dest := range map[string]*listing.Cents{"rent": &c.Rent, "fees": &c.Fees, "cleaning": &c.Cleaning, "utilities": &c.Utilities} {
		*dest, err = amount(f.Get(key))
		if err != nil {
			return c, err
		}
	}
	if c.Rent == 0 {
		return c, invalidForm("Rent must be positive.")
	}
	return c, nil
}

func editValues(l listing.Listing) url.Values {
	f := url.Values{
		"revision": {strconv.FormatInt(l.Revision, 10)},
		"link":     {l.URL}, "address": {l.Address}, "neighborhood": {l.Neighborhood},
		"beds": {strconv.Itoa(l.Beds)}, "note": {l.Note},
		"start": {l.Available.Start}, "end": {l.Available.End},
		"rent": {l.Rent.String()[1:]}, "utilities": {l.Utilities.String()[1:]},
		"fees": {l.Fees.String()[1:]}, "cleaning": {l.Cleaning.String()[1:]},
	}
	if l.Lat != 0 {
		f.Set("located", l.Address)
		f.Set("lat", strconv.FormatFloat(l.Lat, 'f', -1, 64))
		f.Set("lng", strconv.FormatFloat(l.Lng, 'f', -1, 64))
	}
	return f
}

func pin(f url.Values, prefix string) (commute.Point, error) {
	address := strings.TrimSpace(f.Get(prefix + "address"))
	lat, e1 := strconv.ParseFloat(f.Get(prefix+"lat"), 64)
	lng, e2 := strconv.ParseFloat(f.Get(prefix+"lng"), 64)
	p := commute.Point{Lat: lat, Lng: lng}
	if address == "" || address != f.Get(prefix+"located") || e1 != nil || e2 != nil || !p.Manhattan() {
		return commute.Point{}, invalidForm("Choose a Manhattan address from NYC GeoSearch to check both commutes.")
	}
	return p, nil
}
