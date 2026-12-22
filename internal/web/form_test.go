package web

import "testing"

func TestSharedIdentity(t *testing.T) {
	for _, tc := range []struct{ link, site, id string }{
		{"https://m.facebook.com/marketplace/item/42/?ref=abc", "facebook.com", "/marketplace/item/42"},
		{"https://www.airbnb.com/rooms/7?source=x", "airbnb.com", "7"},
		{"https://www.furnishedfinder.com/property/8_1?share=x", "furnishedfinder.com", "/property/8_1"},
		{"https://www.hellolanding.com/homes/abc?startDate=2027-05-22", "hellolanding.com", "/homes/abc"},
	} {
		s, err := parseSource(tc.link)
		if err != nil || s.Site != tc.site || s.SiteListingID != tc.id || s.URL == tc.link {
			t.Fatal(s, err)
		}
	}
}
