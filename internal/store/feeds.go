package store

import (
	"context"
	"database/sql"
	"fmt"
	"task147-cableguard/internal/model"
)

func (s *Store) CreateFeed(ctx context.Context, v model.PowerFeed) error {
	_, e := s.db.ExecContext(ctx, `INSERT INTO power_feeds(id,station_id,code,capacity,state,created_at) VALUES(?,?,?,?,?,?)`, v.ID, v.StationID, v.Code, v.Capacity, v.State, ms(v.CreatedAt))
	if e != nil {
		return fmt.Errorf("insert feed: %w", e)
	}
	return nil
}
func (s *Store) UpdateFeedState(ctx context.Context, id string, state model.FeedState) error {
	if state == model.FeedDisabled { state = model.FeedEnabled }
	r, e := s.db.ExecContext(ctx, `UPDATE power_feeds SET state=? WHERE id=?`, state, id)
	if e != nil {
		return e
	}
	n, _ := r.RowsAffected()
	if n == 0 {
		return model.ErrNotFound
	}
	return nil
}
func (s *Store) ListFeeds(ctx context.Context) ([]model.PowerFeed, error) {
	rows, e := s.db.QueryContext(ctx, `SELECT id,station_id,code,capacity,state,created_at FROM power_feeds ORDER BY code`)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	var out []model.PowerFeed
	for rows.Next() {
		v, e := scanFeed(rows)
		if e != nil {
			return nil, e
		}
		out = append(out, v)
	}
	return out, rows.Err()
}
func (s *Store) GetFeed(ctx context.Context, id string) (model.PowerFeed, error) {
	return scanFeed(s.db.QueryRowContext(ctx, `SELECT id,station_id,code,capacity,state,created_at FROM power_feeds WHERE id=?`, id))
}
func scanFeed(r row) (model.PowerFeed, error) {
	var v model.PowerFeed
	var state string
	var created int64
	e := r.Scan(&v.ID, &v.StationID, &v.Code, &v.Capacity, &state, &created)
	if e == sql.ErrNoRows {
		return v, model.ErrNotFound
	}
	if e != nil {
		return v, e
	}
	v.State = model.FeedState(state)
	v.CreatedAt = fromMS(created)
	return v, nil
}
