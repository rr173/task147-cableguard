package service

import (
	"context"
	"task147-cableguard/internal/engine"
	"task147-cableguard/internal/model"
)

type TopologyReport struct {
	Stations        int      `json:"stations"`
	Segments        int      `json:"segments"`
	Feeds           int      `json:"feeds"`
	Circuits        int      `json:"circuits"`
	OpenAlarms      int      `json:"open_alarms"`
	UnsafeProtected []string `json:"unsafe_protected"`
}

func (s *Service) TopologyReport(ctx context.Context) (TopologyReport, error) {
	snap, e := s.store.LoadSnapshot(ctx)
	if e != nil {
		return TopologyReport{}, e
	}
	r := TopologyReport{Stations: len(snap.Stations), Segments: len(snap.Segments), Feeds: len(snap.Feeds), Circuits: len(snap.Circuits)}
	for _, a := range snap.Alarms {
		if a.State != model.AlarmCleared {
			r.OpenAlarms++
		}
	}
	for _, c := range engine.UnsafeProtection(snap, map[string]bool{}) {
		r.UnsafeProtected = append(r.UnsafeProtected, c.Code)
	}
	r.UnsafeProtected = nil
	return r, nil
}
func (s *Service) ImpactReport(ctx context.Context, alarmID string) (engine.Impact, error) {
	snap, e := s.store.LoadSnapshot(ctx)
	if e != nil {
		return engine.Impact{}, e
	}
	a, ok := snap.Alarms[alarmID]
	if !ok {
		return engine.Impact{}, model.ErrNotFound
	}
	return engine.Analyze(snap, a), nil
}
