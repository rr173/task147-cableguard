package store

import (
	"context"
	"fmt"
	"task147-cableguard/internal/model"
)

func (s *Store) AppendEvent(ctx context.Context, v model.Event) error {
	return s.InTx(ctx, func(tx DBTX) error {
		var next int64
		if e := tx.QueryRowContext(ctx, `SELECT COALESCE(MAX(seq),0)+1 FROM events`).Scan(&next); e != nil {
			return e
		}
		v.Seq = next
		_, e := tx.ExecContext(ctx, `INSERT INTO events(id,seq,kind,entity_id,payload,created_at) VALUES(?,?,?,?,?,?)`, v.ID, v.Seq, v.Kind, v.EntityID, v.Payload, ms(v.CreatedAt))
		if e != nil {
			return fmt.Errorf("append event: %w", e)
		}
		return nil
	})
}
func (s *Store) ListEvents(ctx context.Context) ([]model.Event, error) {
	rows, e := s.db.QueryContext(ctx, `SELECT id,seq,kind,entity_id,payload,created_at FROM events ORDER BY seq`)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	var out []model.Event
	for rows.Next() {
		var v model.Event
		var created int64
		if e := rows.Scan(&v.ID, &v.Seq, &v.Kind, &v.EntityID, &v.Payload, &created); e != nil {
			return nil, e
		}
		v.CreatedAt = fromMS(created)
		out = append(out, v)
	}
	return out, rows.Err()
}
