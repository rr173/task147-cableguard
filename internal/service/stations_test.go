package service

import (
	"context"
	"path/filepath"
	"task147-cableguard/internal/clock"
	"task147-cableguard/internal/model"
	"task147-cableguard/internal/store"
	"testing"
)

func TestSetStationStatusPersistsOffline(t *testing.T) {
	st, e := store.Open(filepath.Join(t.TempDir(), "st.db"))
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
	if e = svc.SetStationStatus(ctx, station.ID, string(model.StationOffline)); e != nil {
		t.Fatalf("set offline: %v", e)
	}
	got, e := svc.GetStation(ctx, station.ID)
	if e != nil {
		t.Fatalf("get: %v", e)
	}
	if got.Status != model.StationOffline {
		t.Fatalf("status=%s want offline", got.Status)
	}
}
