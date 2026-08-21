package store

import (
	"context"
	"path/filepath"
	"task147-cableguard/internal/model"
	"testing"
	"time"
)

func TestStorePersistsStation(t *testing.T) {
	s, e := Open(filepath.Join(t.TempDir(), "state.db"))
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	v := model.LandingStation{ID: "s1", Code: "ST-1", Name: "Station", Region: "north", Status: model.StationOnline, CreatedAt: time.Now()}
	if e = s.CreateStation(context.Background(), v); e != nil {
		t.Fatal(e)
	}
	got, e := s.GetStation(context.Background(), v.ID)
	if e != nil || got.Code != v.Code {
		t.Fatalf("got=%+v err=%v", got, e)
	}
}
