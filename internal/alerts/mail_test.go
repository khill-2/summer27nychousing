package alerts

import (
	"encoding/base64"
	"strings"
	"testing"
)

func TestExtract(t *testing.T) {
	msg := "Content-Type: multipart/alternative; boundary=x\r\n\r\n--x\r\nContent-Type: text/plain\r\n\r\n" +
		"https://airbnb.com/rooms/42?tracking=secret https://airbnb.com.evil.example/rooms/1\r\n" +
		"--x\r\nContent-Type: text/html\r\nContent-Transfer-Encoding: base64\r\n\r\n" +
		base64.StdEncoding.EncodeToString([]byte(`<a href="https://airbnb.com/rooms/42">1</a><a href="https://streeteasy.com/building/foo/1">2</a>`)) + "\r\n--x--\r\n"
	links, err := Extract(strings.NewReader(msg))
	if err != nil || strings.Join(links, " ") != "https://airbnb.com/rooms/42 https://streeteasy.com/building/foo/1" {
		t.Fatal(links, err)
	}
}

func TestShareText(t *testing.T) {
	got := SharedLinks("Look! (https://m.facebook.com/marketplace/item/42/?ref=share), https://www.airbnb.com/rooms/123?token=x https://www.furnishedfinder.com/property/42_1. https://unrelated.example")
	if strings.Join(got, " ") != "https://www.facebook.com/marketplace/item/42/ https://www.airbnb.com/rooms/123 https://www.furnishedfinder.com/property/42_1" {
		t.Fatal(got)
	}
}

func TestSharedSource(t *testing.T) {
	for _, link := range []string{"http://www.streeteasy.com/building/example/3/?from=share", "https://streeteasy.com/building/example/3#details"} {
		src, ok := Source(link)
		if !ok || src.Site != "streeteasy.com" || src.SiteListingID != "/building/example/3" {
			t.Fatal(src)
		}
	}
	if _, ok := Source("https://streeteasy.com/search?q=test"); ok {
		t.Fatal("search accepted")
	}
}

func TestMarketplaceIdentity(t *testing.T) {
	const id = "935641323037716462"
	for _, host := range []string{"www.facebook.com", "m.facebook.com", "facebook.com", "mbasic.facebook.com"} {
		src, ok := Source("https://" + host + "/marketplace/item/" + id + "?ref=search&tracking=private#detail")
		if !ok || src.Site != "facebook.com" || src.SiteListingID != "/marketplace/item/"+id || src.URL != "https://www.facebook.com/marketplace/item/"+id+"/" {
			t.Fatal(src)
		}
	}
	for _, path := range []string{"/share/abc", "/marketplace/nyc/search/", "/marketplace/item/", "/marketplace/item/fake", "/marketplace/item/42/comments", "/marketplace/item/1%2F2"} {
		if _, ok := Source("https://www.facebook.com" + path); ok {
			t.Errorf("accepted %q", path)
		}
	}
}
