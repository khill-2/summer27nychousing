// Package commute estimates weekday door-to-door travel to a 9 AM arrival.
package commute

import (
	_ "embed"
	"encoding/json"
	"math"
)

//go:embed boundary.json
var boundary []byte
var rings [][][2]float64

func init() {
	if err := json.Unmarshal(boundary, &rings); err != nil {
		panic(err)
	}
}

type Point struct{ Lat, Lng float64 }
type Office struct {
	Name, Address string
	Point
}

func (p Point) Manhattan() bool { return p.island() >= 0 }

// Ray casting also separates islands so walks cannot cross the East River.
func (p Point) island() int {
	for i, ring := range rings {
		inside := false
		prev := ring[len(ring)-1]
		for _, cur := range ring {
			if (cur[1] > p.Lat) != (prev[1] > p.Lat) && p.Lng < (prev[0]-cur[0])*(p.Lat-cur[1])/(prev[1]-cur[1])+cur[0] {
				inside = !inside
			}
			prev = cur
		}
		if inside {
			return i
		}
	}
	return -1
}

// Estimate walking along the rotated Manhattan grid at 80 metres per minute.
func walk(a, b Point) int {
	east, north := (a.Lng-b.Lng)*84400, (a.Lat-b.Lat)*111100
	const angle = 29 * math.Pi / 180
	blocks := math.Abs(north*math.Cos(angle)+east*math.Sin(angle)) + math.Abs(east*math.Cos(angle)-north*math.Sin(angle))
	return int(math.Ceil(blocks * 60 / 80))
}
