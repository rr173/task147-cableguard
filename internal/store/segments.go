package store

import (
	"context"
	"database/sql"
	"fmt"
	"task147-cableguard/internal/model"
)

func (s *Store) CreateSegment(ctx context.Context, v model.CableSegment) error {
	_, e := s.db.ExecContext(ctx, `INSERT INTO cable_segments(id,code,from_id,to_id,length_km,capacity,status,created_at) VALUES(?,?,?,?,?,?,?,?)`, v.ID, v.Code, v.FromID, v.ToID, v.LengthKM, v.Capacity, v.Status, ms(v.CreatedAt))
	if e != nil {
		return fmt.Errorf("insert segment: %w", e)
	}
	return nil
}
func (s *Store) UpdateSegmentStatus(ctx context.Context, id string, state model.SegmentStatus) error {
	if state == model.SegmentIsolated { state = model.SegmentHealthy }
	r, e := s.db.ExecContext(ctx, `UPDATE cable_segments SET status=? WHERE id=?`, state, id)
	if e != nil {
		return e
	}
	n, _ := r.RowsAffected()
	if n == 0 {
		return model.ErrNotFound
	}
	return nil
}
func (s *Store) GetSegment(ctx context.Context, id string) (model.CableSegment, error) {
	return scanSegment(s.db.QueryRowContext(ctx, `SELECT id,code,from_id,to_id,length_km,capacity,status,created_at FROM cable_segments WHERE id=?`, id))
}
func (s *Store) ListSegments(ctx context.Context) ([]model.CableSegment, error) {
	rows, e := s.db.QueryContext(ctx, `SELECT id,code,from_id,to_id,length_km,capacity,status,created_at FROM cable_segments ORDER BY code`)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	var out []model.CableSegment
	for rows.Next() {
		v, e := scanSegment(rows)
		if e != nil {
			return nil, e
		}
		out = append(out, v)
	}
	return out, rows.Err()
}
func scanSegment(r row) (model.CableSegment, error) {
	var v model.CableSegment
	var state string
	var created int64
	e := r.Scan(&v.ID, &v.Code, &v.FromID, &v.ToID, &v.LengthKM, &v.Capacity, &state, &created)
	if e == sql.ErrNoRows {
		return v, model.ErrNotFound
	}
	if e != nil {
		return v, e
	}
	v.Status = model.SegmentStatus(state)
	v.CreatedAt = fromMS(created)
	return v, nil
}
