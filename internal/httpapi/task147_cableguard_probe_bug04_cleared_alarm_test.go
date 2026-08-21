package httpapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"task147-cableguard/internal/clock"
	"task147-cableguard/internal/model"
	"task147-cableguard/internal/service"
	"task147-cableguard/internal/store"
	"testing"
)

func TestBug04_ClearedAlarmCannotGeneratePlan(t *testing.T) {
	ctx := context.Background(); st, err := store.Open(filepath.Join(t.TempDir(), "bug04.db")); if err != nil { t.Fatal(err) }; defer st.Close()
	svc := service.New(st, clock.Real{}); station, err := svc.CreateStation(ctx, service.CreateStationInput{Code: "AA", Name: "Alpha", Region: "north"}); if err != nil { t.Fatal(err) }
	peer, err := svc.CreateStation(ctx, service.CreateStationInput{Code: "BB", Name: "Bravo", Region: "south"}); if err != nil { t.Fatal(err) }
	seg, err := svc.CreateSegment(ctx, service.CreateSegmentInput{Code: "AB", FromID: station.ID, ToID: peer.ID, LengthKM: 10, Capacity: 10}); if err != nil { t.Fatal(err) }
	alarm, _, err := svc.ReportAlarm(ctx, service.ReportAlarmInput{Source: "otdr", ExternalID: "cleared", TargetType: string(model.TargetSegment), TargetID: seg.ID, Severity: string(model.SeverityWarning), Message: "settled"}); if err != nil { t.Fatal(err) }
	rr := httptest.NewRecorder(); New(svc).ServeHTTP(rr, httptest.NewRequest(http.MethodPost, "/alarms/"+alarm.ID+"/clear", nil)); if rr.Code != http.StatusOK { t.Fatalf("clear status=%d body=%s", rr.Code, rr.Body.String()) }
	if _, err = svc.GeneratePlan(ctx, alarm.ID); err == nil { t.Fatal("cleared alarm unexpectedly generated an isolation plan") }
}
