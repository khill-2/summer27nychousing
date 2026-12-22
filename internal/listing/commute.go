package listing

import "summer27nychousing/internal/commute"

type Journeys struct{ First, Second commute.Trip }

func (j Journeys) Fits() bool {
	return j.First.Within(commute.DatadogLimit) && j.Second.Within(commute.CitiLimit)
}
func (j Journeys) Pending() bool { return j.First.Minutes == 0 || j.Second.Minutes == 0 }

func (s Settings) Plans() [2]commute.Plan {
	return [2]commute.Plan{commute.To(s.Offices[0].Point), commute.To(s.Offices[1].Point)}
}
func (c Candidate) JourneysTo(plans [2]commute.Plan) Journeys {
	home := commute.Point{Lat: c.Lat, Lng: c.Lng}
	return Journeys{plans[0].From(home), plans[1].From(home)}
}
