package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"task147-cableguard/internal/clock"
	"task147-cableguard/internal/model"
	"task147-cableguard/internal/service"
	"task147-cableguard/internal/store"
	"testing"
)

func TestBug02_GetPlanKeepsPersistedActions(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(filepath.Join(t.TempDir(), "bug02.db"))
	if err != nil { t.Fatal(err) }
	defer st.Close()
	svc := service.New(st, clock.Real{})
	a, err := svc.CreateStation(ctx, service.CreateStationInput{Code: "AA", Name: "Alpha", Region: "north"})
	if err != nil { t.Fatal(err) }
	b, err := svc.CreateStation(ctx, service.CreateStationInput{Code: "BB", Name: "Bravo", Region: "south"})
	if err != nil { t.Fatal(err) }
	seg, err := svc.CreateSegment(ctx, service.CreateSegmentInput{Code: "AB", FromID: a.ID, ToID: b.ID, LengthKM: 10, Capacity: 20})
	if err != nil { t.Fatal(err) }
	alarm, _, err := svc.ReportAlarm(ctx, service.ReportAlarmInput{Source: "otdr", ExternalID: "plan-actions", TargetType: string(model.TargetSegment), TargetID: seg.ID, Severity: string(model.SeverityWarning), Message: "loss"})
	if err != nil { t.Fatal(err) }
	plan, err := svc.GeneratePlan(ctx, alarm.ID)
	if err != nil { t.Fatal(err) }
	rr := httptest.NewRecorder()
	New(svc).ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/plans/"+plan.ID, nil))
	if rr.Code != http.StatusOK { t.Fatalf("status=%d body=%s", rr.Code, rr.Body.String()) }
	var got model.IsolationPlan
	if err = json.NewDecoder(rr.Body).Decode(&got); err != nil { t.Fatal(err) }
	if len(got.Actions) != len(plan.Actions) || len(got.Actions) == 0 {
		t.Fatalf("plan actions were lost after read path: got=%d want=%d", len(got.Actions), len(plan.Actions))
	}
}
