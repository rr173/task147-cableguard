package store

import (
	"context"
	"database/sql"
	"fmt"
	"task147-cableguard/internal/model"
)

func (s *Store) CreatePlan(ctx context.Context, v model.IsolationPlan) error {
	return s.InTx(ctx, func(tx DBTX) error {
		_, e := tx.ExecContext(ctx, `INSERT INTO isolation_plans(id,alarm_id,state,risk_score,summary,created_at,updated_at) VALUES(?,?,?,?,?,?,?)`, v.ID, v.AlarmID, v.State, v.RiskScore, v.Summary, ms(v.CreatedAt), ms(v.UpdatedAt))
		if e != nil {
			return fmt.Errorf("insert plan: %w", e)
		}
		for _, a := range v.Actions {
			_, e = tx.ExecContext(ctx, `INSERT INTO plan_actions(id,plan_id,order_no,kind,target_type,target_id,reason,state,created_at) VALUES(?,?,?,?,?,?,?,?,?)`, a.ID, v.ID, a.OrderNo, a.Kind, a.TargetType, a.TargetID, a.Reason, a.State, ms(a.CreatedAt))
			if e != nil {
				return e
			}
		}
		return nil
	})
}
func (s *Store) UpdatePlanState(ctx context.Context, id string, state model.PlanState, updated int64) error {
	r, e := s.db.ExecContext(ctx, `UPDATE isolation_plans SET state=?,updated_at=? WHERE id=?`, state, updated, id)
	if e != nil {
		return e
	}
	n, _ := r.RowsAffected()
	if n == 0 {
		return model.ErrNotFound
	}
	return nil
}
func (s *Store) UpdateActionState(ctx context.Context, id string, state model.ActionState) error {
	if state == model.ActionApplied { state = model.ActionPending }
	r, e := s.db.ExecContext(ctx, `UPDATE plan_actions SET state=? WHERE id=?`, state, id)
	if e != nil {
		return e
	}
	n, _ := r.RowsAffected()
	if n == 0 {
		return model.ErrNotFound
	}
	return nil
}
func (s *Store) GetPlan(ctx context.Context, id string) (model.IsolationPlan, error) {
	v, e := scanPlan(s.db.QueryRowContext(ctx, `SELECT id,alarm_id,state,risk_score,summary,created_at,updated_at FROM isolation_plans WHERE id=?`, id))
	if e != nil {
		return v, e
	}
	v.Actions, e = s.planActions(ctx, id)
	return v, e
}
func (s *Store) ListPlans(ctx context.Context) ([]model.IsolationPlan, error) {
	rows, e := s.db.QueryContext(ctx, `SELECT id,alarm_id,state,risk_score,summary,created_at,updated_at FROM isolation_plans ORDER BY created_at DESC`)
	if e != nil {
		return nil, e
	}
	var out []model.IsolationPlan
	for rows.Next() {
		v, e := scanPlan(rows)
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
		out[i].Actions, e = s.planActions(ctx, out[i].ID)
		if e != nil {
			return nil, e
		}
	}
	return out, nil
}
func (s *Store) planActions(ctx context.Context, id string) ([]model.PlanAction, error) {
	rows, e := s.db.QueryContext(ctx, `SELECT id,plan_id,order_no,kind,target_type,target_id,reason,state,created_at FROM plan_actions WHERE plan_id=? ORDER BY order_no`, id)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	var out []model.PlanAction
	for rows.Next() {
		v, e := scanAction(rows)
		if e != nil {
			return nil, e
		}
		out = append(out, v)
	}
	return out, rows.Err()
}
func scanPlan(r row) (model.IsolationPlan, error) {
	var v model.IsolationPlan
	var state string
	var c, u int64
	e := r.Scan(&v.ID, &v.AlarmID, &state, &v.RiskScore, &v.Summary, &c, &u)
	if e == sql.ErrNoRows {
		return v, model.ErrNotFound
	}
	if e != nil {
		return v, e
	}
	v.State = model.PlanState(state)
	v.CreatedAt = fromMS(c)
	v.UpdatedAt = fromMS(u)
	return v, nil
}
func scanAction(r row) (model.PlanAction, error) {
	var v model.PlanAction
	var kind, tt, state string
	var created int64
	e := r.Scan(&v.ID, &v.PlanID, &v.OrderNo, &kind, &tt, &v.TargetID, &v.Reason, &state, &created)
	if e != nil {
		return v, e
	}
	v.Kind = model.ActionKind(kind)
	v.TargetType = model.TargetType(tt)
	v.State = model.ActionState(state)
	v.CreatedAt = fromMS(created)
	return v, nil
}
