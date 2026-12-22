package junehomes

import (
	"summer27nychousing/internal/demo"
	"testing"
)

func TestApartmentCards(t *testing.T) {
	data := []byte(`<link rel="next" href="/page2">
 <a href="/residences/new-york-city-ny/test--a"><b>Apartment</b> Available from 05/31/2027 <i>2 Beds</i></a>
 <script type="application/ld+json">{"@type":"Apartment","url":"https://junehomes.com/residences/new-york-city-ny/test--a","offers":{"price":"4500","priceCurrency":"USD","availability":"https://schema.org/InStock"}}</script>`)
	hits, next, err := parse(data, demo.Settings().Stay)
	if err != nil || !next || len(hits) != 1 || hits[0].Home.Available.Start != "2027-05-31" || hits[0].Home.Beds != 2 || hits[0].Home.Rent != 450000 {
		t.Fatal(hits, next, err)
	}
	if _, _, err := parse([]byte("<html>block</html>"), demo.Settings().Stay); err == nil {
		t.Fatal("unexpected page accepted")
	}
}
