package service

import (
	"context"
	"path/filepath"
	"testing"

	"task147-cableguard/internal/clock"
	"task147-cableguard/internal/store"
)

// seedTriangle builds the A-B-C ring used by selfcheck: feeds at A and C,
// protected circuit C1 over AB+BC. Isolating BC leaves a reroute via CA.
func seedTriangle(t *testing.T, svc *Service, ctx context.Context) string {
	t.Helper()
	a, e := svc.CreateStation(ctx, CreateStationInput{Code: "AA", Name: "Alpha", Region: "north"})
	if e != nil {
		t.Fatal(e)
	}
	c, e := svc.CreateStation(ctx, CreateStationInput{Code: "CC", Name: "Charlie", Region: "south"})
	if e != nil {
		t.Fatal(e)
	}
	b, e := svc.CreateStation(ctx, CreateStationInput{Code: "BB", Name: "Bravo", Region: "mid"})
	if e != nil {
		t.Fatal(e)
	}
	if _, e = svc.CreateFeed(ctx, CreateFeedInput{StationID: a.ID, Code: "FA", Capacity: 200}); e != nil {
		t.Fatal(e)
	}
	if _, e = svc.CreateFeed(ctx, CreateFeedInput{StationID: c.ID, Code: "FC", Capacity: 200}); e != nil {
		t.Fatal(e)
	}
	ab, e := svc.CreateSegment(ctx, CreateSegmentInput{Code: "AB", FromID: a.ID, ToID: b.ID, LengthKM: 100, Capacity: 100})
	if e != nil {
		t.Fatal(e)
	}
	bc, e := svc.CreateSegment(ctx, CreateSegmentInput{Code: "BC", FromID: b.ID, ToID: c.ID, LengthKM: 100, Capacity: 100})
	if e != nil {
		t.Fatal(e)
	}
	if _, e = svc.CreateSegment(ctx, CreateSegmentInput{Code: "CA", FromID: c.ID, ToID: a.ID, LengthKM: 150, Capacity: 100}); e != nil {
		t.Fatal(e)
	}
	if _, e = svc.CreateCircuit(ctx, CreateCircuitInput{Code: "C1", Name: "Alpha to Charlie protected", Protected: true, SegmentIDs: []string{ab.ID, bc.ID}}); e != nil {
		t.Fatal(e)
	}
	return bc.ID
}

// TestRecoverCountsExecutingPlan reproduces the restart-recovery bug: a plan that
// already entered the executing state must still be reported as open, otherwise
// the interrupted handling flow is left with no one to pick it up.
func TestRecoverCountsExecutingPlan(t *testing.T) {
	st, e := store.Open(filepath.Join(t.TempDir(), "r.db"))
	if e != nil {
		t.Fatal(e)
	}
	defer st.Close()
	svc := New(st, clock.Real{})
	ctx := context.Background()

	bc := seedTriangle(t, svc, ctx)
	alarm, _, e := svc.ReportAlarm(ctx, ReportAlarmInput{Source: "otdr", ExternalID: "fault-bc", TargetType: "segment", TargetID: bc, Severity: "critical", Message: "loss beyond limit"})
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
	if e = svc.StartPlan(ctx, plan.ID); e != nil {
		t.Fatalf("start plan: %v", e)
	}

	// Service "restarts" — a fresh Service reads the same persisted snapshot.
	restarted := New(st, clock.Real{})
	report, e := restarted.Recover(ctx)
	if e != nil {
		t.Fatal(e)
	}
	if report.OpenPlans != 1 {
		t.Fatalf("expected 1 open plan after restart, got %d", report.OpenPlans)
	}
}
