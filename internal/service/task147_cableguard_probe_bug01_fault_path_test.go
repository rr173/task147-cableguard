package service

import (
	"context"
	"path/filepath"
	"task147-cableguard/internal/clock"
	"task147-cableguard/internal/model"
	"task147-cableguard/internal/store"
	"testing"
)

func TestBug01_PlanDoesNotOfferRerouteThroughFaultedSegment(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(filepath.Join(t.TempDir(), "bug01.db"))
	if err != nil { t.Fatal(err) }
	defer st.Close()
	svc := New(st, clock.Real{})
	a, err := svc.CreateStation(ctx, CreateStationInput{Code: "AA", Name: "Alpha", Region: "north"})
	if err != nil { t.Fatal(err) }
	b, err := svc.CreateStation(ctx, CreateStationInput{Code: "BB", Name: "Bravo", Region: "middle"})
	if err != nil { t.Fatal(err) }
	c, err := svc.CreateStation(ctx, CreateStationInput{Code: "CC", Name: "Charlie", Region: "south"})
	if err != nil { t.Fatal(err) }
	if _, err = svc.CreateFeed(ctx, CreateFeedInput{StationID: a.ID, Code: "FA", Capacity: 100}); err != nil { t.Fatal(err) }
	ab, err := svc.CreateSegment(ctx, CreateSegmentInput{Code: "AB", FromID: a.ID, ToID: b.ID, LengthKM: 10, Capacity: 10})
	if err != nil { t.Fatal(err) }
	bc, err := svc.CreateSegment(ctx, CreateSegmentInput{Code: "BC", FromID: b.ID, ToID: c.ID, LengthKM: 10, Capacity: 10})
	if err != nil { t.Fatal(err) }
	circuit, err := svc.CreateCircuit(ctx, CreateCircuitInput{Code: "AC", Name: "Alpha-Charlie", Protected: true, SegmentIDs: []string{ab.ID, bc.ID}})
	if err != nil { t.Fatal(err) }
	alarm, _, err := svc.ReportAlarm(ctx, ReportAlarmInput{Source: "otdr", ExternalID: "cut-bc", TargetType: string(model.TargetSegment), TargetID: bc.ID, Severity: string(model.SeverityCritical), Message: "cut"})
	if err != nil { t.Fatal(err) }
	plan, err := svc.GeneratePlan(ctx, alarm.ID)
	if err != nil { t.Fatal(err) }
	for _, action := range plan.Actions {
		if action.Kind == model.ActionRerouteCircuit && action.TargetID == circuit.ID {
			t.Fatalf("faulted segment %s has no alternate route, but plan offered reroute action: %+v", bc.Code, action)
		}
	}
}
