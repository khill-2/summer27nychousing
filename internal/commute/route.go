package commute

import (
	"bytes"
	"compress/gzip"
	_ "embed"
	"encoding/json"
	"fmt"
)

const (
	DatadogLimit = 25
	CitiLimit    = 20
)

type Trip struct {
	Minutes int
	Route   string
}

func (t Trip) String() string {
	if t.Minutes == 0 {
		return "Needs pin"
	}
	return fmt.Sprintf("%d min", t.Minutes)
}
func (t Trip) Within(limit int) bool { return t.Minutes > 0 && t.Minutes <= limit }

//go:embed subway.json.gz
var feed []byte

type stop struct {
	Point
	Name   string
	island int
}
type call struct {
	ID   string
	A, D int // seconds relative to 9 AM, New York local time
}
type timetable struct {
	Stops     map[string]*stop
	Transfers map[string]map[string]int
	Trips     []struct {
		Line  string
		Calls []call
	}
}

var subway timetable

func init() {
	z, err := gzip.NewReader(bytes.NewReader(feed))
	if err != nil {
		panic(err)
	}
	defer z.Close()
	if err = json.NewDecoder(z).Decode(&subway); err != nil {
		panic(err)
	}
	for _, s := range subway.Stops {
		s.island = s.Point.island()
	}
}

type leg struct {
	latest int
	route  string
}
type Plan struct {
	office     Point
	island     int
	departures map[string]leg
}

// To works backwards from 9 AM. First find trains with a walk to the
// destination, then permit one scheduled transfer at an MTA interchange.
func To(p Point) Plan {
	plan := Plan{p, p.island(), map[string]leg{}}
	if plan.island < 0 {
		return plan
	}
	exits := map[string]leg{}
	for id, s := range subway.Stops {
		if s.island == plan.island {
			exits[id] = leg{-walk(p, s.Point) - 90, ""}
		}
	}
	plan.scan(exits)
	changes := map[string]leg{}
	for from, links := range subway.Transfers {
		for to, seconds := range links {
			if ride, ok := plan.departures[to]; ok {
				latest := ride.latest - seconds
				if current, found := changes[from]; !found || latest > current.latest || latest == current.latest && ride.route < current.route {
					changes[from] = leg{latest, " · " + ride.route}
				}
			}
		}
	}
	plan.scan(changes)
	return plan
}

func (p Plan) scan(exits map[string]leg) {
	for _, train := range subway.Trips {
		suffix := ""
		for i := len(train.Calls) - 1; i >= 0; i-- {
			c := train.Calls[i]
			station := subway.Stops[c.ID]
			if suffix != "" {
				if prev, ok := p.departures[c.ID]; !ok || c.D > prev.latest {
					p.departures[c.ID] = leg{c.D, train.Line + " from " + station.Name + suffix}
				}
			}
			if exit, ok := exits[c.ID]; ok && c.A <= exit.latest {
				suffix = " to " + station.Name + exit.route
			}
		}
	}
}

// From includes the walk to the station, three minutes to board, transfers,
// the exit walk and any early arrival. Round up before applying the cutoff.
func (p Plan) From(home Point) Trip {
	island := home.island()
	if island < 0 || p.island < 0 {
		return Trip{}
	}
	best := int(1e9)
	route := ""
	if island == p.island {
		best = walk(home, p.office)
		route = "Walk"
	}
	for id, ride := range p.departures {
		s := subway.Stops[id]
		if s.island != island {
			continue
		}
		elapsed := walk(home, s.Point) + 180 - ride.latest
		if elapsed < best || elapsed == best && route != "Walk" && ride.route < route {
			best, route = elapsed, ride.route
		}
	}
	if route == "" {
		return Trip{}
	}
	return Trip{max(1, (best+59)/60), route}
}
