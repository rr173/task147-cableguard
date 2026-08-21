package store

import (
	"context"
	"task147-cableguard/internal/model"
)

func (s *Store) LoadSnapshot(ctx context.Context) (*model.Snapshot, error) {
	stations, e := s.ListStations(ctx)
	if e != nil {
		return nil, e
	}
	segments, e := s.ListSegments(ctx)
	if e != nil {
		return nil, e
	}
	feeds, e := s.ListFeeds(ctx)
	if e != nil {
		return nil, e
	}
	circuits, e := s.ListCircuits(ctx)
	if e != nil {
		return nil, e
	}
	alarms, e := s.ListAlarms(ctx)
	if e != nil {
		return nil, e
	}
	plans, e := s.ListPlans(ctx)
	if e != nil {
		return nil, e
	}
	events, e := s.ListEvents(ctx)
	if e != nil {
		return nil, e
	}
	snap := &model.Snapshot{Stations: map[string]model.LandingStation{}, Segments: map[string]model.CableSegment{}, Feeds: map[string]model.PowerFeed{}, Circuits: map[string]model.Circuit{}, Alarms: map[string]model.Alarm{}, Plans: map[string]model.IsolationPlan{}, Events: events}
	for _, v := range stations {
		snap.Stations[v.ID] = v
	}
	for _, v := range segments {
		snap.Segments[v.ID] = v
	}
	for _, v := range feeds {
		snap.Feeds[v.ID] = v
	}
	for _, v := range circuits {
		snap.Circuits[v.ID] = v
	}
	for _, v := range alarms {
		snap.Alarms[v.ID] = v
	}
	for _, v := range plans {
		snap.Plans[v.ID] = v
	}
	return snap, nil
}
