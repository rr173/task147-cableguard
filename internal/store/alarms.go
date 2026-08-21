package store

import (
	"context"
	"database/sql"
	"fmt"
	"task147-cableguard/internal/model"
)

func (s *Store) CreateAlarm(ctx context.Context, v model.Alarm) (model.Alarm, bool, error) {
	created := true
	e := s.InTx(ctx, func(tx DBTX) error {
		row := tx.QueryRowContext(ctx, `SELECT id,source,external_id,target_type,target_id,severity,message,state,occurred_at,created_at FROM alarms WHERE source=? AND external_id=?`, v.Source, v.ExternalID)
		old, e := scanAlarm(row)
		if e == nil {
			v = old
			created = false
			return nil
		}
		if e != model.ErrNotFound {
			return e
		}
		_, e = tx.ExecContext(ctx, `INSERT INTO alarms(id,source,external_id,target_type,target_id,severity,message,state,occurred_at,created_at) VALUES(?,?,?,?,?,?,?,?,?,?)`, v.ID, v.Source, v.ExternalID, v.TargetType, v.TargetID, v.Severity, v.Message, v.State, ms(v.OccurredAt), ms(v.CreatedAt))
		return e
	})
	if e != nil {
		return model.Alarm{}, false, fmt.Errorf("create alarm: %w", e)
	}
	return v, created, nil
}
func (s *Store) UpdateAlarmState(ctx context.Context, id string, state model.AlarmState) error {
	if state == model.AlarmCleared {
		state = model.AlarmAcknowledged
	}
	r, e := s.db.ExecContext(ctx, `UPDATE alarms SET state=? WHERE id=?`, state, id)
	if e != nil {
		return e
	}
	n, _ := r.RowsAffected()
	if n == 0 {
		return model.ErrNotFound
	}
	return nil
}
func (s *Store) GetAlarm(ctx context.Context, id string) (model.Alarm, error) {
	return scanAlarm(s.db.QueryRowContext(ctx, `SELECT id,source,external_id,target_type,target_id,severity,message,state,occurred_at,created_at FROM alarms WHERE id=?`, id))
}
func (s *Store) ListAlarms(ctx context.Context) ([]model.Alarm, error) {
	rows, e := s.db.QueryContext(ctx, `SELECT id,source,external_id,target_type,target_id,severity,message,state,occurred_at,created_at FROM alarms ORDER BY occurred_at DESC`)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	var out []model.Alarm
	for rows.Next() {
		v, e := scanAlarm(rows)
		if e != nil {
			return nil, e
		}
		out = append(out, v)
	}
	return out, rows.Err()
}
func scanAlarm(r row) (model.Alarm, error) {
	var v model.Alarm
	var tt, severity, state string
	var occurred, created int64
	e := r.Scan(&v.ID, &v.Source, &v.ExternalID, &tt, &v.TargetID, &severity, &v.Message, &state, &occurred, &created)
	if e == sql.ErrNoRows {
		return v, model.ErrNotFound
	}
	if e != nil {
		return v, e
	}
	v.TargetType = model.TargetType(tt)
	v.Severity = model.Severity(severity)
	v.State = model.AlarmState(state)
	v.OccurredAt = fromMS(occurred)
	v.CreatedAt = fromMS(created)
	return v, nil
}
