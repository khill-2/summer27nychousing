package store

import (
	"context"
	"summer27nychousing/internal/listing"
	"time"
)

// Update leaves source identity intact. Note edits do not create price events.
func (s *Store) Update(ctx context.Context, id, revision int64, c listing.Candidate, actor string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	result, err := tx.ExecContext(ctx, `UPDATE listings SET revision=revision+1,
 neighborhood=$1,address=$2,lat=$3,lng=$4,beds=$5,start=$6,"end"=$7,note=$8,edited_by=$9,edited=$10
 WHERE id=$11 AND revision=$12`, c.Neighborhood, c.Address, c.Lat, c.Lng, c.Beds, c.Available.Start, c.Available.End, c.Note, actor, time.Now().Unix(), id, revision)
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
 WHERE listing_id=$1 ORDER BY id DESC LIMIT 1`, id).Scan(&previous.Rent, &previous.Fees, &previous.Cleaning, &previous.Utilities)
	if err != nil {
		return err
	}
	if previous != c.Price {
		_, err = tx.ExecContext(ctx, `INSERT INTO price_history(listing_id,rent,fees,cleaning,utilities,actor)
 VALUES($1,$2,$3,$4,$5,$6)`, id, c.Rent, c.Fees, c.Cleaning, c.Utilities, actor)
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
	rows, err := s.db.QueryContext(ctx, `SELECT rent,fees,cleaning,utilities,recorded,coalesce(actor,added_by)
 FROM price_history JOIN listings ON listings.id=listing_id WHERE listing_id=$1 ORDER BY price_history.id DESC`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var quotes []Quote
	for rows.Next() {
		var q Quote
		var epoch int64
		if err := rows.Scan(&q.Rent, &q.Fees, &q.Cleaning, &q.Utilities, &epoch, &q.Actor); err != nil {
			return nil, err
		}
		q.Date = time.Unix(epoch, 0).UTC().Format(time.DateTime)
		quotes = append(quotes, q)
	}
	return quotes, rows.Err()
}
