package service

import (
	"context"
	"path/filepath"
	"task147-cableguard/internal/clock"
	"task147-cableguard/internal/store"
	"testing"
)

func TestAlarmReportIsIdempotent(t *testing.T) {
	st, e := store.Open(filepath.Join(t.TempDir(), "a.db"))
	if e != nil {
		t.Fatal(e)
	}
	defer st.Close()
	svc := New(st, clock.Real{})
	ctx := context.Background()
	station, e := svc.CreateStation(ctx, CreateStationInput{Code: "ST-1", Name: "One", Region: "north"})
	if e != nil {
		t.Fatal(e)
	}
	first, created, e := svc.ReportAlarm(ctx, ReportAlarmInput{Source: "sensor", ExternalID: "same", TargetType: "station", TargetID: station.ID, Severity: "warning", Message: "warm"})
	if e != nil || !created {
		t.Fatalf("first=%+v created=%v err=%v", first, created, e)
	}
	second, created, e := svc.ReportAlarm(ctx, ReportAlarmInput{Source: "sensor", ExternalID: "same", TargetType: "station", TargetID: station.ID, Severity: "warning", Message: "warm"})
	if e != nil || created || second.ID != first.ID {
		t.Fatalf("second=%+v created=%v err=%v", second, created, e)
	}
}
