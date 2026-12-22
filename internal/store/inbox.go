package store

import (
	"context"
	"summer27nychousing/internal/listing"
)

type Lead struct {
	ID        int64
	URL, User string
}

func (s *Store) Queue(ctx context.Context, sources []listing.Source, user string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, source := range sources {
		_, err = tx.ExecContext(ctx, `INSERT INTO candidates(payload,added_by,site,source_id)
 SELECT $1,$2,$3,$4 WHERE NOT EXISTS(SELECT 1 FROM listing_sources WHERE site=$5 AND site_listing_id=$6)
 ON CONFLICT(site,source_id) DO NOTHING`, source.URL, user, source.Site, source.SiteListingID, source.Site, source.SiteListingID)
		if err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *Store) Inbox(ctx context.Context) ([]Lead, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT id,payload,added_by FROM candidates ORDER BY id DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var leads []Lead
	for rows.Next() {
		var l Lead
		if err := rows.Scan(&l.ID, &l.URL, &l.User); err != nil {
			return nil, err
		}
		leads = append(leads, l)
	}
	return leads, rows.Err()
}

func (s *Store) Dismiss(ctx context.Context, id int64) error {
	_, err := s.db.ExecContext(ctx, "DELETE FROM candidates WHERE id=$1", id)
	return err
}
