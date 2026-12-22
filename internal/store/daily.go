package store

import (
	"context"
	"slices"
	"summer27nychousing/internal/discovery"
	"summer27nychousing/internal/listing"
)

// SaveDaily publishes the report and inbox additions in one transaction.
// Retained hits from failed providers remain visible but are never requeued.
func (s *Store) SaveDaily(ctx context.Context, d discovery.Report) (discovery.Report, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return discovery.Report{}, err
	}
	defer tx.Rollback()
	d.Sources = slices.Clone(d.Sources)
	d.Added = 0
	for i, p := range d.Sources {
		d.Sources[i].Added = 0
		if p.Failed {
			continue
		}
		var links []listing.Source
		for _, h := range d.Hits {
			if h.Home.Site == p.Site {
				links = append(links, h.Home.Source)
			}
		}
		n, err := importLinks(ctx, tx, links, p.Name)
		if err != nil {
			return discovery.Report{}, err
		}
		for _, h := range d.Hits {
			if h.Home.Site != p.Site {
				continue
			}
			reopened, err := observe(ctx, tx, h)
			if err != nil {
				return discovery.Report{}, err
			}
			n += reopened
		}
		d.Sources[i].Added = n
		d.Added += n
	}
	if err = saveState(ctx, tx, "daily", d); err != nil {
		return discovery.Report{}, err
	}
	if err = tx.Commit(); err != nil {
		return discovery.Report{}, err
	}
	return d, nil
}
