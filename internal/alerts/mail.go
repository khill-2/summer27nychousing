// Package alerts extracts direct housing links without fetching or retaining email content.
package alerts

import (
	"bytes"
	"encoding/base64"
	"errors"
	"io"
	"mime"
	"mime/multipart"
	"mime/quotedprintable"
	"net/mail"
	"net/url"
	"regexp"
	"strings"

	"golang.org/x/net/html"
)

var plainURL = regexp.MustCompile(`https://[^\s<>"']+`)
var sites = map[string][]string{
	"airbnb.com":          {"/rooms/"},
	"streeteasy.com":      {"/building/", "/rental/"},
	"leasebreak.com":      {"/short-term-rental-details/"},
	"listingsproject.com": {"/listings/"},
	"liveohana.ai":        {"/listing/", "/listings/"},
	"liveohana.com":       {"/listing/", "/listings/"},
	"furnishedfinder.com": {"/property/"},
}

// Direct strips tracking data and rejects unsupported listing URLs.
func Direct(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.User != nil {
		return ""
	}
	host := strings.TrimPrefix(strings.ToLower(u.Host), "www.")
	for _, prefix := range sites[host] {
		if strings.HasPrefix(u.Path, prefix) && len(u.Path) > len(prefix) {
			u.RawQuery, u.Fragment, u.ForceQuery = "", "", false
			return u.String()
		}
	}
	return ""
}

func Extract(r io.Reader) ([]string, error) {
	const limit = 2 << 20
	data, err := io.ReadAll(io.LimitReader(r, limit+1))
	if err != nil || len(data) > limit {
		return nil, errors.New("unable to read alert within size limit")
	}
	m, err := mail.ReadMessage(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	var links []string
	add := func(raw string) {
		if link := Direct(raw); link != "" && !seen[link] && len(links) < 50 {
			seen[link] = true
			links = append(links, link)
		}
	}
	err = walk(m.Header, m.Body, 0, add)
	return links, err
}

func walk(h mail.Header, r io.Reader, depth int, add func(string)) error {
	if depth > 8 {
		return errors.New("too many nested parts")
	}
	if strings.HasPrefix(strings.ToLower(h.Get("Content-Disposition")), "attachment") {
		return nil
	}
	kind, params, err := mime.ParseMediaType(h.Get("Content-Type"))
	if err != nil && h.Get("Content-Type") != "" {
		return err
	}
	switch strings.ToLower(h.Get("Content-Transfer-Encoding")) {
	case "base64":
		r = base64.NewDecoder(base64.StdEncoding, r)
	case "quoted-printable":
		r = quotedprintable.NewReader(r)
	}
	switch {
	case strings.HasPrefix(kind, "multipart/"):
		reader := multipart.NewReader(r, params["boundary"])
		for {
			part, err := reader.NextRawPart()
			if err == io.EOF {
				return nil
			}
			if err != nil {
				return err
			}
			if err = walk(mail.Header(part.Header), part, depth+1, add); err != nil {
				return err
			}
		}
	case kind == "text/plain" || kind == "":
		body, err := io.ReadAll(r)
		if err != nil {
			return err
		}
		for _, link := range plainURL.FindAllString(string(body), -1) {
			add(strings.TrimRight(link, ".,);"))
		}
	case kind == "text/html":
		z := html.NewTokenizer(r)
		for {
			switch z.Next() {
			case html.ErrorToken:
				if z.Err() == io.EOF {
					return nil
				}
				return z.Err()
			case html.StartTagToken:
				token := z.Token()
				if token.Data == "a" {
					for _, attr := range token.Attr {
						if attr.Key == "href" {
							add(attr.Val)
						}
					}
				}
			}
		}
	}
	return nil
}
