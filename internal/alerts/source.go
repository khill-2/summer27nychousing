package alerts

import (
	"net/url"
	"strings"
	"summer27nychousing/internal/listing"
)

// Source uses a common identity across feeds, shared text and manual entry.
// Manual submissions may also use independent rental sites.
func Source(link string) (listing.Source, bool) {
	var c listing.Source
	u, err := url.Parse(strings.TrimSpace(link))
	if err != nil || u.Hostname() == "" || u.User != nil || (u.Scheme != "https" && u.Scheme != "http") {
		return c, false
	}
	host := strings.TrimPrefix(strings.ToLower(u.Host), "www.")
	if sites[host] != nil || host == "m.facebook.com" {
		u.Scheme = "https"
		direct := Direct(u.String())
		if direct == "" {
			return c, false
		}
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
		return c, false
	}
	return c, true
}
