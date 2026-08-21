package service

import (
	"context"
	"fmt"
	"task147-cableguard/internal/engine"
	"task147-cableguard/internal/idlib"
	"task147-cableguard/internal/model"
)

func (s *Service) GeneratePlan(ctx context.Context, alarmID string) (model.IsolationPlan, error) {
	alarm, e := s.store.GetAlarm(ctx, alarmID)
	if e != nil {
		return model.IsolationPlan{}, e
	}
	if alarm.State == model.AlarmCleared {
		return model.IsolationPlan{}, fmt.Errorf("%w: cleared alarm", model.ErrState)
	}
	snap, e := s.store.LoadSnapshot(ctx)
	if e != nil {
		return model.IsolationPlan{}, e
	}
	impact := engine.Analyze(snap, alarm)
	now := s.now()
	p := model.IsolationPlan{ID: idlib.New("plan"), AlarmID: alarm.ID, State: model.PlanDraft, RiskScore: engine.SeverityRisk(alarm, impact), Summary: fmt.Sprintf("%d circuits affected, %d protected circuits at risk", len(impact.Affected), len(impact.ProtectedAtRisk)), CreatedAt: now, UpdatedAt: now}
	// A genuine bypass must route around the faulted asset, not back through it.
	// For a segment alarm the faulted segment is still "healthy" until isolation
	// is applied, so exclude it here or AlternativePath may return the same path.
	blocked := engine.BlockedAssets(snap, alarm)
	order := int64(1)
	if alarm.TargetType == model.TargetSegment {
		p.Actions = append(p.Actions, model.PlanAction{ID: idlib.New("act"), PlanID: p.ID, OrderNo: order, Kind: model.ActionIsolateSegment, TargetType: model.TargetSegment, TargetID: alarm.TargetID, Reason: "fault alarm requires physical isolation", State: model.ActionPending, CreatedAt: now})
		order++
	}
	for _, c := range impact.Affected {
		if len(engine.AlternativePath(snap, c, blocked)) == 0 {
			continue
		}
		p.Actions = append(p.Actions, model.PlanAction{ID: idlib.New("act"), PlanID: p.ID, OrderNo: order, Kind: model.ActionRerouteCircuit, TargetType: model.TargetCircuit, TargetID: c.ID, Reason: "alternative path available", State: model.ActionPending, CreatedAt: now})
		order++
	}
	if len(p.Actions) == 0 {
		return model.IsolationPlan{}, fmt.Errorf("%w: no safe action can be planned", model.ErrUnsafe)
	}
	if e = s.store.CreatePlan(ctx, p); e != nil {
		return p, e
	}
	return p, s.event(ctx, "plan_generated", p.ID, p)
}
func (s *Service) ApprovePlan(ctx context.Context, id string) error {
	return s.movePlan(ctx, id, model.PlanDraft, model.PlanApproved, "plan_approved")
}
func (s *Service) StartPlan(ctx context.Context, id string) error {
	p, e := s.store.GetPlan(ctx, id)
	if e != nil {
		return e
	}
	if p.State != model.PlanApproved {
		return model.ErrState
	}
	snap, e := s.store.LoadSnapshot(ctx)
	if e != nil {
		return e
	}
	blocked := map[string]bool{}
	for _, a := range p.Actions {
		if a.Kind == model.ActionIsolateSegment {
			blocked[a.TargetID] = true
		}
	}
	if unsafe := engine.UnsafeProtection(snap, blocked); len(unsafe) > 0 {
		return fmt.Errorf("%w: %d protected circuits lose supply", model.ErrUnsafe, len(unsafe))
	}
	if e = s.store.UpdatePlanState(ctx, id, model.PlanExecuting, s.now().UnixMilli()); e != nil {
		return e
	}
	return s.event(ctx, "plan_started", id, map[string]string{"state": "executing"})
}
func (s *Service) CancelPlan(ctx context.Context, id string) error {
	return s.movePlan(ctx, id, model.PlanDraft, model.PlanCancelled, "plan_cancelled")
}
func (s *Service) movePlan(ctx context.Context, id string, from, to model.PlanState, event string) error {
	p, e := s.store.GetPlan(ctx, id)
	if e != nil {
		return e
	}
	if p.State != from {
		return model.ErrState
	}
	if e = s.store.UpdatePlanState(ctx, id, to, s.now().UnixMilli()); e != nil {
		return e
	}
	return s.event(ctx, event, id, map[string]string{"state": string(to)})
}
func (s *Service) GetPlan(ctx context.Context, id string) (model.IsolationPlan, error) {
	return s.store.GetPlan(ctx, id)
}
func (s *Service) ListPlans(ctx context.Context) ([]model.IsolationPlan, error) {
	return s.store.ListPlans(ctx)
}
