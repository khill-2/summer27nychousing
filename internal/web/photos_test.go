package web

import (
	"net/url"
	"strings"
	"testing"
)

func TestPhotoLinks(t *testing.T) {
	base, _ := url.Parse("https://liveohana.ai/listing/unit")
	for _, tc := range []struct{ markup, want string }{
		{`<meta property="og:image" content="/cover"><script type="application/ld+json">{"itemOffered":{"image":["/one","/two","/two"]}}</script>`, "https://liveohana.ai/one https://liveohana.ai/two"},
		{`<meta name="twitter:image" content="https://a0.muscache.com/a.jpg">`, "https://a0.muscache.com/a.jpg"},
		{`<meta property="og:image" content="http://localhost"><meta property="og:image" content="https://evilzillowstatic.com/a">`, ""},
	} {
		if got := strings.Join(photoLinks(strings.NewReader(tc.markup), base), " "); got != tc.want {
			t.Fatal(got)
		}
	}
}
