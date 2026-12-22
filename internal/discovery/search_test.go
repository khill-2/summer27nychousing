package discovery

import "testing"

func TestCorridor(t *testing.T) {
	for _, tc := range []struct {
		lat, lng float64
		want     bool
	}{
		{40.707, -74.011, true}, {40.757, -73.985, true}, {40.768, -73.983, true}, {40.769, -73.963, false}, {40.792, -73.971, false},
	} {
		if inCorridor(tc.lat, tc.lng) != tc.want {
			t.Errorf("unexpected search boundary for %v", tc)
		}
	}
}
