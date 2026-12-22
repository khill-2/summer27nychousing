package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"

	"summer27nychousing/internal/discovery"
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
	_, err = tx.ExecContext(ctx, `UPDATE candidates SET payload=$1,snapshot=$2,seen_at=$3 WHERE site=$4 AND source_id=$5 AND dismissed=0`, c.URL, string(raw), now, c.Site, c.SiteListingID)
	return int(n), err
}
