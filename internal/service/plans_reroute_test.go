package service

import (
	"context"
	"testing"
	"task147-cableguard/internal/clock"
	"task147-cableguard/internal/model"
	"task147-cableguard/internal/store"
)

// newService opens a fresh in-memory SQLite DB-backed service for each test.
func newService(t *testing.T) *Service {
	t.Helper()
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { st.Close() })
	return New(st, clock.Fixed{Value: fixedNow})
}

// buildLine builds A-B-C with segments AB and BC (no A-C bypass), feeds at A and C,
// and a protected circuit A->C over AB+BC. The single available path between the
// circuit endpoints is through BC, so a BC fibre break leaves no alternative route.
func buildLine(t *testing.T, s *Service) (bcID string) {
	t.Helper()
	ctx := context.Background()
	a, err := s.CreateStation(ctx, CreateStationInput{Code: "AA", Name: "Alpha", Region: "north"})
	if err != nil {
		t.Fatalf("create station A: %v", err)
	}
	b, err := s.CreateStation(ctx, CreateStationInput{Code: "BB", Name: "Bravo", Region: "mid"})
	if err != nil {
		t.Fatalf("create station B: %v", err)
	}
	c, err := s.CreateStation(ctx, CreateStationInput{Code: "CC", Name: "Charlie", Region: "south"})
	if err != nil {
		t.Fatalf("create station C: %v", err)
	}
	if _, err := s.CreateFeed(ctx, CreateFeedInput{StationID: a.ID, Code: "FA", Capacity: 200}); err != nil {
		t.Fatalf("create feed A: %v", err)
	}
	if _, err := s.CreateFeed(ctx, CreateFeedInput{StationID: c.ID, Code: "FC", Capacity: 200}); err != nil {
		t.Fatalf("create feed C: %v", err)
	}
	ab, err := s.CreateSegment(ctx, CreateSegmentInput{Code: "AB", FromID: a.ID, ToID: b.ID, LengthKM: 100, Capacity: 100})
	if err != nil {
		t.Fatalf("create segment AB: %v", err)
	}
	bc, err := s.CreateSegment(ctx, CreateSegmentInput{Code: "BC", FromID: b.ID, ToID: c.ID, LengthKM: 100, Capacity: 100})
	if err != nil {
		t.Fatalf("create segment BC: %v", err)
	}
	if _, err := s.CreateCircuit(ctx, CreateCircuitInput{Code: "C1", Name: "Alpha to Charlie", Protected: true, SegmentIDs: []string{ab.ID, bc.ID}}); err != nil {
		t.Fatalf("create circuit: %v", err)
	}
	return bc.ID
}

// buildTriangle builds A-B-C with AB, BC and a CA bypass, and a protected circuit
// A->C over AB+BC. With BC faulted, the CA segment gives a genuine bypass.
func buildTriangle(t *testing.T, s *Service) (bcID string) {
	bcID = buildLine(t, s)
	ctx := context.Background()
	snap, err := s.store.LoadSnapshot(ctx)
	if err != nil {
		t.Fatalf("load snapshot: %v", err)
	}
	var aID, cID string
	for _, seg := range snap.Segments {
		if seg.Code == "AB" {
			aID = seg.FromID
		}
		if seg.Code == "BC" {
			cID = seg.ToID
		}
	}
	if _, err := s.CreateSegment(ctx, CreateSegmentInput{Code: "CA", FromID: cID, ToID: aID, LengthKM: 150, Capacity: 100}); err != nil {
		t.Fatalf("create segment CA: %v", err)
	}
	return bcID
}

func reportSegmentAlarm(t *testing.T, s *Service, segID string) model.Alarm {
	t.Helper()
	ctx := context.Background()
	a, created, err := s.ReportAlarm(ctx, ReportAlarmInput{Source: "otdr", ExternalID: "fault-" + segID, TargetType: "segment", TargetID: segID, Severity: "critical", Message: "fibre break"})
	if err != nil || !created {
		t.Fatalf("report alarm: created=%v err=%v", created, err)
	}
	return a
}

func countReroutes(p model.IsolationPlan) int {
	n := 0
	for _, a := range p.Actions {
		if a.Kind == model.ActionRerouteCircuit {
			n++
		}
	}
	return n
}

func TestGeneratePlan_NoBypass_OmitsRerouteAction(t *testing.T) {
	s := newService(t)
	bcID := buildLine(t, s)
	alarm := reportSegmentAlarm(t, s, bcID)

	plan, err := s.GeneratePlan(context.Background(), alarm.ID)
	if err != nil {
		t.Fatalf("GeneratePlan with no bypass returned err %v; want a plan that isolates only the faulted segment", err)
	}
	if n := countReroutes(plan); n != 0 {
		t.Fatalf("expected 0 reroute actions when no alternative route exists, got %d (actions=%+v)", n, plan.Actions)
	}
	// The plan must still isolate the faulted segment.
	var isolateFound bool
	for _, a := range plan.Actions {
		if a.Kind == model.ActionIsolateSegment && a.TargetID == bcID {
			isolateFound = true
		}
	}
	if !isolateFound {
		t.Fatalf("plan should still isolate the faulted segment, actions=%+v", plan.Actions)
	}
}

func TestGeneratePlan_WithBypass_GeneratesRerouteAction(t *testing.T) {
	s := newService(t)
	bcID := buildTriangle(t, s)
	alarm := reportSegmentAlarm(t, s, bcID)

	plan, err := s.GeneratePlan(context.Background(), alarm.ID)
	if err != nil {
		t.Fatalf("GeneratePlan returned err %v", err)
	}
	if n := countReroutes(plan); n != 1 {
		t.Fatalf("expected 1 reroute action when a genuine bypass exists, got %d (actions=%+v)", n, plan.Actions)
	}
}
