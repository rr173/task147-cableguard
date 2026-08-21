package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"task147-cableguard/internal/clock"
	"task147-cableguard/internal/service"
	"task147-cableguard/internal/store"
)

func TestHealthEndpoint(t *testing.T) {
	st, e := store.Open(filepath.Join(t.TempDir(), "api.db"))
	if e != nil {
		t.Fatal(e)
	}
	defer st.Close()
	rr := httptest.NewRecorder()
	New(service.New(st, clock.Real{})).ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/health", nil))
	if rr.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rr.Code, rr.Body.String())
	}
}

// TestRecoveryEndpointReportsExecutingPlan verifies that a restart's recovery
// result still recognizes a plan that has entered the executing state, so the
// interrupted handling flow is not silently abandoned.
func TestRecoveryEndpointReportsExecutingPlan(t *testing.T) {
	st, e := store.Open(filepath.Join(t.TempDir(), "rec.db"))
	if e != nil {
		t.Fatal(e)
	}
	defer st.Close()
	svc := service.New(st, clock.Real{})
	ctx := context.Background()

	a, _ := svc.CreateStation(ctx, service.CreateStationInput{Code: "AA", Name: "Alpha", Region: "n"})
	c, _ := svc.CreateStation(ctx, service.CreateStationInput{Code: "CC", Name: "Charlie", Region: "s"})
	b, _ := svc.CreateStation(ctx, service.CreateStationInput{Code: "BB", Name: "Bravo", Region: "m"})
	_, _ = svc.CreateFeed(ctx, service.CreateFeedInput{StationID: a.ID, Code: "FA", Capacity: 200})
	_, _ = svc.CreateFeed(ctx, service.CreateFeedInput{StationID: c.ID, Code: "FC", Capacity: 200})
	ab, _ := svc.CreateSegment(ctx, service.CreateSegmentInput{Code: "AB", FromID: a.ID, ToID: b.ID, LengthKM: 100, Capacity: 100})
	bc, _ := svc.CreateSegment(ctx, service.CreateSegmentInput{Code: "BC", FromID: b.ID, ToID: c.ID, LengthKM: 100, Capacity: 100})
	_, _ = svc.CreateSegment(ctx, service.CreateSegmentInput{Code: "CA", FromID: c.ID, ToID: a.ID, LengthKM: 150, Capacity: 100})
	_, _ = svc.CreateCircuit(ctx, service.CreateCircuitInput{Code: "C1", Name: "Alpha to Charlie protected", Protected: true, SegmentIDs: []string{ab.ID, bc.ID}})
	alarm, _, e := svc.ReportAlarm(ctx, service.ReportAlarmInput{Source: "otdr", ExternalID: "fault-bc", TargetType: "segment", TargetID: bc.ID, Severity: "critical", Message: "loss beyond limit"})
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

	// A fresh service over the persisted store models a restart.
	api := New(service.New(st, clock.Real{}))
	rr := httptest.NewRecorder()
	api.ServeHTTP(rr, httptest.NewRequest(http.MethodPost, "/recovery", nil))
	if rr.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rr.Code, rr.Body.String())
	}
	var report service.RecoveryReport
	if e := json.Unmarshal(rr.Body.Bytes(), &report); e != nil {
		t.Fatal(e)
	}
	if report.OpenPlans != 1 {
		t.Fatalf("expected 1 open plan in recovery result, got %d", report.OpenPlans)
	}
}
