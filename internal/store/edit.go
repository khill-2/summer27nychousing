package store

import (
	"context"
	"summer27nychousing/internal/listing"
)

// Update leaves source identity intact. Note edits do not create price events.
func (s *Store) Update(ctx context.Context, id, revision int64, c listing.Candidate, actor string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	result, err := tx.ExecContext(ctx, `UPDATE listings SET revision=revision+1,
 neighborhood=?,address=?,lat=?,lng=?,beds=?,start=?,end=?,note=?,edited_by=?,edited=unixepoch()
 WHERE id=? AND revision=?`, c.Neighborhood, c.Address, c.Lat, c.Lng, c.Beds, c.Available.Start, c.Available.End, c.Note, actor, id, revision)
	if err != nil {
		return err
	}
	count, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return ErrConflict
	}
	var previous listing.Price
	err = tx.QueryRowContext(ctx, `SELECT rent,fees,cleaning,utilities FROM price_history
 WHERE listing_id=? ORDER BY id DESC LIMIT 1`, id).Scan(&previous.Rent, &previous.Fees, &previous.Cleaning, &previous.Utilities)
	if err != nil {
		return err
	}
	if previous != c.Price {
		_, err = tx.ExecContext(ctx, `INSERT INTO price_history(listing_id,rent,fees,cleaning,utilities,actor)
 VALUES(?,?,?,?,?,?)`, id, c.Rent, c.Fees, c.Cleaning, c.Utilities, actor)
		if err != nil {
			return err
		}
	}
	return tx.Commit()
}

type Quote struct {
	listing.Price
	Date, Actor string
}

func (s *Store) History(ctx context.Context, id int64) ([]Quote, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT rent,fees,cleaning,utilities,datetime(recorded,'unixepoch'),coalesce(actor,added_by)
 FROM price_history JOIN listings ON listings.id=listing_id WHERE listing_id=? ORDER BY price_history.id DESC`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var quotes []Quote
	for rows.Next() {
		var q Quote
		if err := rows.Scan(&q.Rent, &q.Fees, &q.Cleaning, &q.Utilities, &q.Date, &q.Actor); err != nil {
			return nil, err
		}
		quotes = append(quotes, q)
	}
	return quotes, rows.Err()
}
