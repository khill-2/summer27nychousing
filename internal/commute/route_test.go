package commute

import "testing"

func TestBorough(t *testing.T) {
	for _, tc := range []struct {
		point Point
		ok    bool
	}{
		{Point{40.758, -73.985}, true}, {Point{40.714, -74.007}, true},
		{Point{40.755, -73.925}, false}, {Point{40.73, -73.954}, false},
		{Point{40.752, -74.033}, false}, {Point{}, false},
	} {
		if tc.point.Manhattan() != tc.ok {
			t.Errorf("borough %v", tc)
		}
	}
}

func TestRoutes(t *testing.T) {
	for _, minutes := range []int{0, 1, 24, 25, 26, 50} {
		if (Trip{Minutes: minutes}).Within(DatadogLimit) != (minutes > 0 && minutes <= 25) {
			t.Fatal(minutes)
		}
	}
	home := Point{40.7527, -73.9772}
	if got := To(Point{}).From(home); got.Minutes != 0 {
		t.Fatal(got)
	}
	if got := To(Point{40.753, -73.977}).From(home); !got.Within(DatadogLimit) || got.Route != "Walk" {
		t.Fatal(got)
	}
	if got := To(Point{40.713, -74.004}).From(home); got.Route == "" || got.Route == "Walk" || got.Minutes < 10 {
		t.Fatal(got)
	}
}
