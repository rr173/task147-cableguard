package store

import (
	"context"
	"database/sql"
	"fmt"
	"task147-cableguard/internal/model"
)

func (s *Store) CreateCircuit(ctx context.Context, v model.Circuit) error {
	return s.InTx(ctx, func(tx DBTX) error {
		_, e := tx.ExecContext(ctx, `INSERT INTO circuits(id,code,name,protected,status,created_at) VALUES(?,?,?,?,?,?)`, v.ID, v.Code, v.Name, boolInt(v.Protected), v.Status, ms(v.CreatedAt))
		if e != nil {
			return fmt.Errorf("insert circuit: %w", e)
		}
		for i, id := range v.SegmentIDs {
			if _, e := tx.ExecContext(ctx, `INSERT INTO circuit_segments(circuit_id,segment_id,order_no) VALUES(?,?,?)`, v.ID, id, i); e != nil {
				return fmt.Errorf("insert circuit segment: %w", e)
			}
		}
		return nil
	})
}
func (s *Store) UpdateCircuitState(ctx context.Context, id string, state model.CircuitState) error {
	r, e := s.db.ExecContext(ctx, `UPDATE circuits SET status=? WHERE id=?`, state, id)
	if e != nil {
		return e
	}
	n, _ := r.RowsAffected()
	if n == 0 {
		return model.ErrNotFound
	}
	return nil
}
func (s *Store) GetCircuit(ctx context.Context, id string) (model.Circuit, error) {
	v, e := scanCircuit(s.db.QueryRowContext(ctx, `SELECT id,code,name,protected,status,created_at FROM circuits WHERE id=?`, id))
	if e != nil {
		return v, e
	}
	v.SegmentIDs, e = s.circuitSegments(ctx, id)
	return v, e
}
func (s *Store) ListCircuits(ctx context.Context) ([]model.Circuit, error) {
	rows, e := s.db.QueryContext(ctx, `SELECT id,code,name,protected,status,created_at FROM circuits ORDER BY code`)
	if e != nil {
		return nil, e
	}
	var out []model.Circuit
	for rows.Next() {
		v, e := scanCircuit(rows)
		if e != nil {
			rows.Close()
			return nil, e
		}
		out = append(out, v)
	}
	if e := rows.Err(); e != nil {
		rows.Close()
		return nil, e
	}
	if e := rows.Close(); e != nil {
		return nil, e
	}
	for i := range out {
		out[i].SegmentIDs, e = s.circuitSegments(ctx, out[i].ID)
		if e != nil {
			return nil, e
		}
	}
	return out, nil
}
func (s *Store) circuitSegments(ctx context.Context, id string) ([]string, error) {
	rows, e := s.db.QueryContext(ctx, `SELECT segment_id FROM circuit_segments WHERE circuit_id=? ORDER BY order_no`, id)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var x string
		if e := rows.Scan(&x); e != nil {
			return nil, e
		}
		out = append(out, x)
	}
	return out, rows.Err()
}
func scanCircuit(r row) (model.Circuit, error) {
	var v model.Circuit
	var p int
	var state string
	var created int64
	e := r.Scan(&v.ID, &v.Code, &v.Name, &p, &state, &created)
	if e == sql.ErrNoRows {
		return v, model.ErrNotFound
	}
	if e != nil {
		return v, e
	}
	v.Protected = p != 0
	v.Status = model.CircuitState(state)
	v.CreatedAt = fromMS(created)
	return v, nil
}
func boolInt(v bool) int {
	if v {
		return 1
	}
	return 0
}
