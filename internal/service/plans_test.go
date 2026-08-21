package service

import (
	"context"
	"errors"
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

func TestPlanRejectedForClearedAlarm(t *testing.T) {
	st, e := store.Open(filepath.Join(t.TempDir(), "pc.db"))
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
	if e = svc.ClearAlarm(ctx, alarm.ID); e != nil {
		t.Fatalf("clear alarm: %v", e)
	}
	if _, e = svc.GeneratePlan(ctx, alarm.ID); !errors.Is(e, model.ErrState) {
		t.Fatalf("expected ErrState for cleared alarm, got %v", e)
	}
	cleared, e := svc.GetAlarm(ctx, alarm.ID)
	if e != nil {
		t.Fatal(e)
	}
	if cleared.State != model.AlarmCleared {
		t.Fatalf("alarm state=%s, want cleared", cleared.State)
	}
}
