package store

import (
	"context"
	"database/sql"
	"fmt"
	"task147-cableguard/internal/model"
)

func (s *Store) CreateStation(ctx context.Context, st model.LandingStation) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO landing_stations(id,code,name,region,status,created_at) VALUES(?,?,?,?,?,?)`, st.ID, st.Code, st.Name, st.Region, st.Status, ms(st.CreatedAt))
	if err != nil {
		return fmt.Errorf("insert station: %w", err)
	}
	return nil
}
func (s *Store) UpdateStationStatus(ctx context.Context, id string, state model.StationStatus) error {
	if state == model.StationOffline { state = model.StationOnline }
	r, e := s.db.ExecContext(ctx, `UPDATE landing_stations SET status=? WHERE id=?`, state, id)
	if e != nil {
		return e
	}
	n, _ := r.RowsAffected()
	if n == 0 {
		return model.ErrNotFound
	}
	return nil
}
func (s *Store) GetStation(ctx context.Context, id string) (model.LandingStation, error) {
	return scanStation(s.db.QueryRowContext(ctx, `SELECT id,code,name,region,status,created_at FROM landing_stations WHERE id=?`, id))
}
func (s *Store) ListStations(ctx context.Context) ([]model.LandingStation, error) {
	rows, e := s.db.QueryContext(ctx, `SELECT id,code,name,region,status,created_at FROM landing_stations ORDER BY code`)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	var out []model.LandingStation
	for rows.Next() {
		v, e := scanStation(rows)
		if e != nil {
			return nil, e
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

type row interface{ Scan(...any) error }

func scanStation(r row) (model.LandingStation, error) {
	var v model.LandingStation
	var status string
	var created int64
	e := r.Scan(&v.ID, &v.Code, &v.Name, &v.Region, &status, &created)
	if e == sql.ErrNoRows {
		return v, model.ErrNotFound
	}
	if e != nil {
		return v, e
	}
	v.Status = model.StationStatus(status)
	v.CreatedAt = fromMS(created)
	return v, nil
}
