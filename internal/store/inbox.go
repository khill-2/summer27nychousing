package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"strings"
	"summer27nychousing/internal/discovery"
	"summer27nychousing/internal/listing"
	"time"
)

type Lead struct {
	Snapshot                  *discovery.Hit
	Seen                      string
	Previous                  listing.Cents
	ID                        int64
	URL, User, Site, SourceID string
}

func (s *Store) Queue(ctx context.Context, sources []listing.Source, user string) error {
	_, err := s.Import(ctx, sources, user)
	return err
}

// Import counts only new leads. Retain dismissed identities across retries.
func (s *Store) Import(ctx context.Context, sources []listing.Source, user string) (int, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	added, err := importLinks(ctx, tx, sources, user)
	if err != nil {
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return added, nil
}

func importLinks(ctx context.Context, tx *sql.Tx, sources []listing.Source, user string) (int, error) {
	added := 0
	for _, source := range sources {
		result, err := tx.ExecContext(ctx, `INSERT INTO candidates(payload,added_by,site,source_id)
 SELECT $1,$2,$3,$4 WHERE NOT EXISTS(SELECT 1 FROM listing_sources WHERE site=$5 AND site_listing_id=$6)
 ON CONFLICT(site,source_id) DO NOTHING`, source.URL, user, source.Site, source.SiteListingID, source.Site, source.SiteListingID)
		if err != nil {
			return 0, err
		}
		n, err := result.RowsAffected()
		if err != nil {
			return 0, err
		}
		added += int(n)
	}
	return added, nil
}

func (s *Store) Inbox(ctx context.Context) ([]Lead, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id,payload,added_by,COALESCE(site,''),COALESCE(source_id,''),COALESCE(snapshot,''),COALESCE(seen_at,0),
 COALESCE((SELECT rent FROM lead_prices p WHERE p.site=c.site AND p.source_id=c.source_id ORDER BY p.id DESC LIMIT 1 OFFSET 1),0) FROM candidates c WHERE dismissed=0 ORDER BY id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var leads []Lead
	for rows.Next() {
		var l Lead
		var raw string
		var seen int64
		if err := rows.Scan(&l.ID, &l.URL, &l.User, &l.Site, &l.SourceID, &raw, &seen, &l.Previous); err != nil {
			return nil, err
		}
		if raw != "" {
			if err := json.Unmarshal([]byte(raw), &l.Snapshot); err != nil {
				return nil, err
			}
			l.Seen = time.Unix(seen, 0).UTC().Format("Jan 2, 2006")
		}
		leads = append(leads, l)
	}
	return leads, rows.Err()
}

func (s *Store) Dismiss(ctx context.Context, id int64) error {
	_, err := s.db.ExecContext(ctx, `UPDATE candidates SET dismissed=1, payload='',snapshot=NULL,
 dismissed_rent=(SELECT rent FROM lead_prices p WHERE p.site=candidates.site AND p.source_id=candidates.source_id ORDER BY p.id DESC LIMIT 1)
 WHERE id=$1 AND dismissed=0`, id)
	return err
}

func (l Lead) MarketplaceID() string { return strings.TrimPrefix(l.SourceID, "/marketplace/item/") }
