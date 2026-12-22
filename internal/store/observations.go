package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"

	"summer27nychousing/internal/discovery"
	"summer27nychousing/internal/listing"
)

// Keep advertised rents separate from the roommates' confirmed costs.
func observe(ctx context.Context, tx *sql.Tx, h discovery.Hit) (int, error) {
	c := h.Home
	if c.Rent <= 0 {
		return 0, nil
	}
	now := time.Now().Unix()
	starting := 0
	if h.FromPrice {
		starting = 1
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO lead_prices(site,source_id,observed,rent,starting) VALUES($1,$2,$3,$4,$5)`, c.Site, c.SiteListingID, now, c.Rent, starting); err != nil {
		return 0, err
	}
	raw, err := json.Marshal(h)
	if err != nil {
		return 0, err
	}
	// The baseline is frozen at dismissal so several small reductions add up.
	result, err := tx.ExecContext(ctx, `UPDATE candidates SET dismissed=0,dismissed_rent=NULL
 WHERE site=$1 AND source_id=$2 AND dismissed=1 AND dismissed_rent >= $3`, c.Site, c.SiteListingID, c.Rent+discovery.DropThreshold)
	if err != nil {
		return 0, err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return 0, err
	}
	// A pre-upgrade dismissal or a manually queued link may have no price.
	// Establish its first observed baseline without reopening it.
	_, err = tx.ExecContext(ctx, `UPDATE candidates SET
 payload=CASE WHEN dismissed=0 THEN $1 ELSE payload END,
 snapshot=CASE WHEN dismissed=0 THEN $2 ELSE snapshot END,
 seen_at=CASE WHEN dismissed=0 THEN $3 ELSE seen_at END,
 dismissed_rent=CASE WHEN dismissed=1 THEN COALESCE(dismissed_rent,$4) ELSE NULL END
 WHERE site=$5 AND source_id=$6`, c.URL, string(raw), now, c.Rent, c.Site, c.SiteListingID)
	return int(n), err
}

type AdvertisedRent struct {
	Date      string
	Rent      listing.Cents
	FromPrice bool
}

// AdvertisedHistory follows the source identity even after a lead is saved.
func (s *Store) AdvertisedHistory(ctx context.Context, site, id string) ([]AdvertisedRent, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT observed,rent,starting FROM lead_prices WHERE site=$1 AND source_id=$2 ORDER BY id DESC LIMIT 30`, site, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var history []AdvertisedRent
	for rows.Next() {
		var r AdvertisedRent
		var epoch int64
		var starting int
		if err := rows.Scan(&epoch, &r.Rent, &starting); err != nil {
			return nil, err
		}
		r.Date = time.Unix(epoch, 0).UTC().Format("Jan 2, 2006 15:04")
		r.FromPrice = starting == 1
		history = append(history, r)
	}
	return history, rows.Err()
}
