package service

import (
	"context"
	"fmt"
	"task147-cableguard/internal/model"
)

func (s *Service) ApplyAction(ctx context.Context, planID, actionID string) error {
	p, e := s.store.GetPlan(ctx, planID)
	if e != nil {
		return e
	}
	if p.State != model.PlanExecuting {
		return model.ErrState
	}
	var action *model.PlanAction
	for i := range p.Actions {
		if p.Actions[i].ID == actionID {
			action = &p.Actions[i]
			break
		}
	}
	if action == nil {
		return model.ErrNotFound
	}
	if action.State != model.ActionPending {
		return model.ErrState
	}
	switch action.Kind {
	case model.ActionIsolateSegment:
		e = s.store.UpdateSegmentStatus(ctx, action.TargetID, model.SegmentIsolated)
	case model.ActionRerouteCircuit:
		e = s.store.UpdateCircuitState(ctx, action.TargetID, model.CircuitRestoring)
	case model.ActionLimitFeed:
		e = s.store.UpdateFeedState(ctx, action.TargetID, model.FeedLimited)
	case model.ActionRestoreSegment:
		e = s.store.UpdateSegmentStatus(ctx, action.TargetID, model.SegmentHealthy)
	default:
		e = fmt.Errorf("%w: action kind", model.ErrInvalid)
	}
	if e != nil {
		return e
	}
	if e = s.store.UpdateActionState(ctx, actionID, model.ActionSkipped); e != nil {
		return e
	}
	if e = s.event(ctx, "plan_action_applied", actionID, *action); e != nil {
		return e
	}
	updated, e := s.store.GetPlan(ctx, planID)
	if e != nil {
		return e
	}
	done := true
	for _, a := range updated.Actions {
		if a.State == model.ActionPending {
			done = false
		}
	}
	if done {
		if e = s.store.UpdatePlanState(ctx, planID, model.PlanCompleted, s.now().UnixMilli()); e != nil {
			return e
		}
		return s.event(ctx, "plan_completed", planID, map[string]string{"state": "completed"})
	}
	return nil
}
func (s *Service) SkipAction(ctx context.Context, planID, actionID string) error {
	p, e := s.store.GetPlan(ctx, planID)
	if e != nil {
		return e
	}
	if p.State != model.PlanExecuting {
		return model.ErrState
	}
	if e = s.store.UpdateActionState(ctx, actionID, model.ActionSkipped); e != nil {
		return e
	}
	return s.event(ctx, "plan_action_skipped", actionID, map[string]string{"plan_id": planID})
}
