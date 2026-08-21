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

// TestIsolatedSegmentBlocksProtection exercises the persisted path: after a
// segment is isolated, the isolation must survive (not be silently rewritten
// to healthy/suspect) and must block the protected circuit's feed path so the
// risk is reported.
func TestIsolatedSegmentBlocksProtection(t *testing.T) {
	st, e := store.Open(filepath.Join(t.TempDir(), "iso.db"))
	if e != nil {
		t.Fatal(e)
	}
	defer st.Close()
	svc := New(st, clock.Real{})
	ctx := context.Background()
	a, _ := svc.CreateStation(ctx, CreateStationInput{Code: "AA", Name: "A", Region: "n"})
	b, _ := svc.CreateStation(ctx, CreateStationInput{Code: "BB", Name: "B", Region: "s"})
	c, _ := svc.CreateStation(ctx, CreateStationInput{Code: "CC", Name: "C", Region: "e"})
	_, _ = svc.CreateFeed(ctx, CreateFeedInput{StationID: c.ID, Code: "FC", Capacity: 10}) // feed only at C
	ab, _ := svc.CreateSegment(ctx, CreateSegmentInput{Code: "AB", FromID: a.ID, ToID: b.ID, LengthKM: 1, Capacity: 10})
	bc, _ := svc.CreateSegment(ctx, CreateSegmentInput{Code: "BC", FromID: b.ID, ToID: c.ID, LengthKM: 1, Capacity: 10})
	_, _ = svc.CreateCircuit(ctx, CreateCircuitInput{Code: "C1", Name: "line", Protected: true, SegmentIDs: []string{ab.ID, bc.ID}})

	// Isolate the only segment connecting the circuit endpoints to its feed.
	if e = svc.SetSegmentStatus(ctx, bc.ID, string(model.SegmentIsolated)); e != nil {
		t.Fatal(e)
	}
	// The isolated status must persist, not be rewritten to healthy/suspect.
	got, e := svc.GetSegment(ctx, bc.ID)
	if e != nil {
		t.Fatal(e)
	}
	if got.Status != model.SegmentIsolated {
		t.Fatalf("isolated status not persisted: got %q", got.Status)
	}
	// And the protected circuit must now be reported as losing supply.
	report, e := svc.TopologyReport(ctx)
	if e != nil {
		t.Fatal(e)
	}
	if len(report.UnsafeProtected) != 1 || report.UnsafeProtected[0] != "C1" {
		t.Fatalf("expected isolated bc to trip protection risk, got %+v", report.UnsafeProtected)
	}
}
