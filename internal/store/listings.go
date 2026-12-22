package store

import (
	"context"
	"errors"
	"time"

	"summer27nychousing/internal/listing"
)

var ErrDuplicate = errors.New("listing already saved")
var ErrConflict = errors.New("listing changed or action unavailable")

func (s *Store) Add(ctx context.Context, c listing.Candidate, user string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var id int64
	err = tx.QueryRowContext(ctx, `INSERT INTO listings(neighborhood,beds,start,"end",note,added_by,address,lat,lng)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9) RETURNING id`, c.Neighborhood, c.Beds, c.Available.Start, c.Available.End, c.Note, user, c.Address, c.Lat, c.Lng).Scan(&id)
	if err != nil {
		return err
	}
	res, err := tx.ExecContext(ctx, `INSERT INTO listing_sources(listing_id,site,site_listing_id,url)
 VALUES($1,$2,$3,$4) ON CONFLICT(site,site_listing_id) DO NOTHING`, id, c.Site, c.SiteListingID, c.URL)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrDuplicate
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO price_history(listing_id,rent,fees,cleaning,utilities)
 VALUES($1,$2,$3,$4,$5)`, id, c.Rent, c.Fees, c.Cleaning, c.Utilities)
	if err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, "DELETE FROM candidates WHERE site=$1 AND source_id=$2", c.Site, c.SiteListingID); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) List(ctx context.Context) ([]listing.Listing, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT l.id,l.neighborhood,l.beds,l.start,l."end",l.note,l.address,l.lat,l.lng,l.added,l.added_by,l.revision,
 s.site,s.site_listing_id,s.url,p.rent,p.fees,p.cleaning,p.utilities,
 coalesce(a.action,''),coalesce(a.actor,'')
 FROM listings l JOIN listing_sources s ON s.listing_id=l.id AND (s.site,s.site_listing_id)=(SELECT site,site_listing_id FROM listing_sources WHERE listing_id=l.id ORDER BY site,site_listing_id LIMIT 1)
 JOIN price_history p ON p.id=(SELECT max(id) FROM price_history WHERE listing_id=l.id)
 LEFT JOIN current_actions a ON a.id=(SELECT max(id) FROM current_actions WHERE listing_id=l.id)
 ORDER BY l.id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []listing.Listing
	for rows.Next() {
		var l listing.Listing
		var added int64
		err = rows.Scan(&l.ID, &l.Neighborhood, &l.Beds, &l.Available.Start, &l.Available.End, &l.Note, &l.Address, &l.Lat, &l.Lng, &added, &l.AddedBy, &l.Revision,
			&l.Site, &l.SiteListingID, &l.URL, &l.Rent, &l.Fees, &l.Cleaning, &l.Utilities, &l.Action, &l.Actor)
		if err != nil {
			return nil, err
		}
		l.Added = time.Unix(added, 0)
		l.Status = listing.Active
		switch l.Action {
		case "Gone":
			l.Status = listing.Gone
		case "Pass":
			l.Status = listing.Hidden
		}
		result = append(result, l)
	}
	return result, rows.Err()
}

// Act checks the revision so a stale Undo cannot reverse another user's new decision.
func (s *Store) Act(ctx context.Context, id, revision int64, user, action string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	res, err := tx.ExecContext(ctx, "UPDATE listings SET revision=revision+1 WHERE id=$1 AND revision=$2", id, revision)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrConflict
	}
	var reverses *int64
	switch action {
	case "Shortlist", "Contacted", "Pass", "Gone":
	case "Undo":
		err = tx.QueryRowContext(ctx, "SELECT max(id) FROM current_actions WHERE listing_id=$1", id).Scan(&reverses)
		if err != nil {
			return err
		}
		if reverses == nil {
			return ErrConflict
		}
	default:
		return ErrConflict
	}
	_, err = tx.ExecContext(ctx, "INSERT INTO user_actions(listing_id,actor,action,reverses) VALUES($1,$2,$3,$4)", id, user, action, reverses)
	if err != nil {
		return err
	}
	return tx.Commit()
}
