package listing

import "testing"

func TestFit(t *testing.T) {
	if Summer().Stay.Nights() != 91 {
		t.Fatal("expected 91 nights")
	}

	for _, tc := range []struct{ start, end, want string }{
		{"2027-05-01", "2027-09-01", "Full fit"},
		{"2027-05-23", "2027-08-23", "1 night uncovered"},
		{"2027-05-27", "2027-08-17", "9 nights uncovered"},
		{"2027-06-05", "2027-08-23", "14 nights uncovered"},
		{"2027-06-06", "2027-08-23", "No fit"},
		{"2027-08-23", "2027-09-01", "No fit"},
	} {
		if got := Summer().Stay.Fit(Window{tc.start, tc.end}); got != tc.want {
			t.Errorf("%v got %s", tc, got)
		}
	}
	if (Window{"2027-03-13", "2027-03-15"}).Nights() != 2 {
		t.Fatal("DST")
	}
}

func TestMonthly(t *testing.T) {
	for _, tc := range []struct {
		p      Price
		months int
		want   Cents
	}{
		{Price{Rent: 540000}, 3, 540000},
		{Price{500000, 60000, 30000, 10000}, 3, 540000},
		{Price{100, 1, 0, 0}, 2, 101},
		{Price{100, 1, 0, 0}, 3, 100},
	} {
		if got := tc.p.Monthly(tc.months); got != tc.want {
			t.Errorf("%v got %s", tc, got)
		}
	}
}

func TestBothCommutesRequired(t *testing.T) {
	for _, tc := range []struct {
		one, two int
		want     bool
	}{
		{25, 20, true}, {19, 21, false}, {21, 19, true}, {10, 26, false}, {26, 10, false}, {0, 12, false}, {22, 0, false},
	} {
		var j Journeys
		j.First.Minutes, j.Second.Minutes = tc.one, tc.two
		if j.Fits() != tc.want {
			t.Errorf("unexpected fit for %v", tc)
		}
	}
}

func TestWeekendOptions(t *testing.T) {
	s := Summer()
	options := s.TravelOptions()
	seen := map[Window]bool{}
	for _, w := range options {
		if seen[w] || w.Nights() < 91 || w.Nights() > 93 || s.Stay.Fit(w) != "Full fit" {
			t.Fatal(w)
		}
		seen[w] = true
	}
	if len(seen) != 4 || !seen[Window{"2027-05-22", "2027-08-22"}] {
		t.Fatal(options)
	}
	s.Stay.End = "2027-08-25"
	if len(s.TravelOptions()) != 1 || s.TravelOptions()[0] != s.Stay {
		t.Fatal("custom dates changed")
	}
}
