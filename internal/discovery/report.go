package discovery

type SourceStatus struct {
	Name, Site, Success      string
	Checked, Eligible, Added int
	Limited, Failed          bool
}
type Report struct {
	Sources          []SourceStatus
	Attempt, Success string
	Checked, Added   int
	Limited, Failed  bool
	Hits             []Hit
}

func (d Report) Stale(site string) bool {
	for _, p := range d.Sources {
		if site == p.Site {
			return p.Failed
		}
	}
	return d.Failed
}
