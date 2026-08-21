package store

import (
	"context"
	"path/filepath"
	"task147-cableguard/internal/model"
	"testing"
	"time"
)

func TestStorePersistsStation(t *testing.T) {
	s, e := Open(filepath.Join(t.TempDir(), "state.db"))
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	v := model.LandingStation{ID: "s1", Code: "ST-1", Name: "Station", Region: "north", Status: model.StationOnline, CreatedAt: time.Now()}
	if e = s.CreateStation(context.Background(), v); e != nil {
		t.Fatal(e)
	}
	got, e := s.GetStation(context.Background(), v.ID)
	if e != nil || got.Code != v.Code {
		t.Fatalf("got=%+v err=%v", got, e)
	}
}

// TestStoreUpdateActionStatePersistsApplied guards against the store silently
// rewriting "applied" back to "pending" (regression: a confirmed action could
// never reach a terminal state, so its plan never completed).
func TestStoreUpdateActionStatePersistsApplied(t *testing.T) {
	s, e := Open(filepath.Join(t.TempDir(), "act.db"))
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	ctx := context.Background()
	now := time.Now()

	station := model.LandingStation{ID: "st-1", Code: "ST-1", Name: "Station", Region: "north", Status: model.StationOnline, CreatedAt: now}
	if e = s.CreateStation(ctx, station); e != nil {
		t.Fatal(e)
	}
	segment := model.CableSegment{ID: "seg-1", Code: "SG-1", FromID: "st-1", ToID: "st-1", LengthKM: 1, Capacity: 10, Status: model.SegmentHealthy, CreatedAt: now}
	if e = s.CreateSegment(ctx, segment); e != nil {
		t.Fatal(e)
	}
	if _, _, e = s.CreateAlarm(ctx, model.Alarm{ID: "alm-1", Source: "otdr", ExternalID: "x", TargetType: model.TargetSegment, TargetID: "seg-1", Severity: model.SeverityCritical, Message: "cut", State: model.AlarmOpen, OccurredAt: now, CreatedAt: now}); e != nil {
		t.Fatal(e)
	}
	if e = s.CreatePlan(ctx, model.IsolationPlan{
		ID:        "plan-1",
		AlarmID:   "alm-1",
		State:     model.PlanExecuting,
		RiskScore: 1,
		Summary:   "test",
		CreatedAt: now,
		UpdatedAt: now,
		Actions: []model.PlanAction{{
			ID:         "act-1",
			PlanID:     "plan-1",
			OrderNo:    1,
			Kind:       model.ActionIsolateSegment,
			TargetType: model.TargetSegment,
			TargetID:   "seg-1",
			Reason:     "test",
			State:      model.ActionPending,
			CreatedAt:  now,
		}},
	}); e != nil {
		t.Fatal(e)
	}
	if e = s.UpdateActionState(ctx, "act-1", model.ActionApplied); e != nil {
		t.Fatal(e)
	}
	p, e := s.GetPlan(ctx, "plan-1")
	if e != nil {
		t.Fatal(e)
	}
	if p.Actions[0].State != model.ActionApplied {
		t.Fatalf("action state=%s, want applied", p.Actions[0].State)
	}
}
