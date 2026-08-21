package service

import (
	"context"
	"path/filepath"
	"task147-cableguard/internal/clock"
	"task147-cableguard/internal/model"
	"task147-cableguard/internal/store"
	"testing"
)

func TestPlanRejectsUnsafeIsolation(t *testing.T) {
	st, e := store.Open(filepath.Join(t.TempDir(), "p.db"))
	if e != nil {
		t.Fatal(e)
	}
	defer st.Close()
	svc := New(st, clock.Real{})
	ctx := context.Background()
	a, _ := svc.CreateStation(ctx, CreateStationInput{Code: "AA", Name: "A", Region: "n"})
	b, _ := svc.CreateStation(ctx, CreateStationInput{Code: "BB", Name: "B", Region: "s"})
	_, _ = svc.CreateFeed(ctx, CreateFeedInput{StationID: a.ID, Code: "FA", Capacity: 10})
	seg, _ := svc.CreateSegment(ctx, CreateSegmentInput{Code: "AB", FromID: a.ID, ToID: b.ID, LengthKM: 1, Capacity: 10})
	_, _ = svc.CreateCircuit(ctx, CreateCircuitInput{Code: "C1", Name: "line", Protected: true, SegmentIDs: []string{seg.ID}})
	alarm, _, e := svc.ReportAlarm(ctx, ReportAlarmInput{Source: "x", ExternalID: "1", TargetType: "segment", TargetID: seg.ID, Severity: "critical", Message: "cut"})
	if e != nil {
		t.Fatal(e)
	}
	plan, e := svc.GeneratePlan(ctx, alarm.ID)
	if e != nil {
		t.Fatal(e)
	}
	if e = svc.ApprovePlan(ctx, plan.ID); e != nil {
		t.Fatal(e)
	}
	if e = svc.StartPlan(ctx, plan.ID); e == nil {
		t.Fatal("unsafe plan started")
	}
}

// TestApplyActionClosesPlan verifies that confirming execution of every action
// marks each action as applied and completes the plan, closing the loop on
// executed operations (regression: actions stayed skipped/pending and the plan
// never completed).
func TestApplyActionClosesPlan(t *testing.T) {
	st, e := store.Open(filepath.Join(t.TempDir(), "apply.db"))
	if e != nil {
		t.Fatal(e)
	}
	defer st.Close()
	svc := New(st, clock.Real{})
	ctx := context.Background()

	// Triangle A-B-C with feeds at A and C: isolating BC still leaves both
	// endpoints powered (FA@A, FC@C), so the plan is safe to start.
	a, _ := svc.CreateStation(ctx, CreateStationInput{Code: "AA", Name: "A", Region: "n"})
	b, _ := svc.CreateStation(ctx, CreateStationInput{Code: "BB", Name: "B", Region: "m"})
	c, _ := svc.CreateStation(ctx, CreateStationInput{Code: "CC", Name: "C", Region: "s"})
	_, _ = svc.CreateFeed(ctx, CreateFeedInput{StationID: a.ID, Code: "FA", Capacity: 10})
	_, _ = svc.CreateFeed(ctx, CreateFeedInput{StationID: c.ID, Code: "FC", Capacity: 10})
	ab, _ := svc.CreateSegment(ctx, CreateSegmentInput{Code: "AB", FromID: a.ID, ToID: b.ID, LengthKM: 1, Capacity: 10})
	bc, _ := svc.CreateSegment(ctx, CreateSegmentInput{Code: "BC", FromID: b.ID, ToID: c.ID, LengthKM: 1, Capacity: 10})
	_, _ = svc.CreateSegment(ctx, CreateSegmentInput{Code: "CA", FromID: c.ID, ToID: a.ID, LengthKM: 1, Capacity: 10})
	_, _ = svc.CreateCircuit(ctx, CreateCircuitInput{Code: "C1", Name: "loop", Protected: true, SegmentIDs: []string{ab.ID, bc.ID}})

	alarm, _, e := svc.ReportAlarm(ctx, ReportAlarmInput{Source: "otdr", ExternalID: "bc", TargetType: "segment", TargetID: bc.ID, Severity: "critical", Message: "loss beyond limit"})
	if e != nil {
		t.Fatal(e)
	}
	plan, e := svc.GeneratePlan(ctx, alarm.ID)
	if e != nil {
		t.Fatal(e)
	}
	if len(plan.Actions) < 2 {
		t.Fatalf("expected at least 2 actions, got %d", len(plan.Actions))
	}
	if e = svc.ApprovePlan(ctx, plan.ID); e != nil {
		t.Fatal(e)
	}
	if e = svc.StartPlan(ctx, plan.ID); e != nil {
		t.Fatal(e)
	}

	for _, a := range plan.Actions {
		if e = svc.ApplyAction(ctx, plan.ID, a.ID); e != nil {
			t.Fatalf("apply %s: %v", a.ID, e)
		}
		// Re-applying a finished action must be rejected so it cannot flip
		// back into a non-terminal state.
		if e = svc.ApplyAction(ctx, plan.ID, a.ID); e == nil {
			t.Fatalf("re-apply of %s should be rejected", a.ID)
		}
	}

	got, e := svc.GetPlan(ctx, plan.ID)
	if e != nil {
		t.Fatal(e)
	}
	if got.State != model.PlanCompleted {
		t.Fatalf("plan state=%s, want completed", got.State)
	}
	for i, a := range got.Actions {
		if a.State != model.ActionApplied {
			t.Fatalf("action %d state=%s, want applied", i, a.State)
		}
	}
}
