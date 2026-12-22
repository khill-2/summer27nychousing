package listing

import (
	"fmt"
	"summer27nychousing/internal/commute"
	"time"
)

type Status string

const (
	Active  Status = "active"
	CheckMe Status = "check-me"
	Hidden  Status = "hidden"
	Gone    Status = "gone"
)

type Source struct{ Site, SiteListingID, URL string }
type Candidate struct {
	Source
	Price
	Available                   Window
	Neighborhood, Note, Address string
	Lat, Lng                    float64
	Beds                        int
}
type Listing struct {
	FromPrice bool
	PhotoURLs []string
	Trips     Journeys
	Candidate
	ID                     int64
	Status                 Status
	Added                  time.Time
	AddedBy, Action, Actor string
	Revision               int64
}

type Settings struct {
	Offices          [2]commute.Office
	Stay             Window
	Months, Bedrooms int
	Budget           Cents
}

func Summer() Settings {
	return Settings{Stay: Window{"2027-05-22", "2027-08-21"}, Months: 3, Bedrooms: 2, Budget: 540000}
}

type Cents int64

func (c Cents) String() string { return fmt.Sprintf("$%d.%02d", c/100, c%100) }

type Price struct{ Rent, Fees, Cleaning, Utilities Cents }

// Monthly spreads one-time costs over the stay, rounding half cents up.
func (p Price) Monthly(months int) Cents {
	n := Cents(months)
	return p.Rent + p.Utilities + (p.Fees+p.Cleaning+n/2)/n
}

// Window uses ISO New York calendar dates with exclusive checkout.
// UTC midnights are day counters so DST never changes the night count.
type Window struct{ Start, End string }

func (w Window) Nights() int {
	a, e1 := time.Parse(time.DateOnly, w.Start)
	b, e2 := time.Parse(time.DateOnly, w.End)
	if e1 != nil || e2 != nil || !b.After(a) {
		return 0
	}
	return int((b.Unix() - a.Unix()) / 86400)
}
func (w Window) Fit(available Window) string {
	overlap := Window{max(w.Start, available.Start), min(w.End, available.End)}.Nights()
	gap := w.Nights() - overlap
	switch {
	case overlap == 0 || gap > 14:
		return "No fit"
	case gap == 0:
		return "Full fit"
	case gap == 1:
		return "1 night uncovered"
	default:
		return fmt.Sprintf("%d nights uncovered", gap)
	}
}

// Total uses unrounded costs for the entire stay.
func (p Price) Total(months int) Cents {
	return (p.Rent+p.Utilities)*Cents(months) + p.Fees + p.Cleaning
}
func (p Price) Each(months int) Cents { return (p.Total(months) + Cents(months)) / (2 * Cents(months)) }

// TravelOptions lists the four weekend stays around the internship. Stay is
// their intersection, so a full fit covers at least one valid itinerary.
// A custom window always uses exactly the dates entered.
func (s Settings) TravelOptions() []Window {
	if s.Stay != Summer().Stay {
		return []Window{s.Stay}
	}
	return []Window{s.Stay, {s.Stay.Start, "2027-08-22"}, {"2027-05-21", s.Stay.End}, {"2027-05-21", "2027-08-22"}}
}
