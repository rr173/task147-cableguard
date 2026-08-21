package engine

import (
	"fmt"
	"task147-cableguard/internal/model"
)

type Topology struct {
	Stations map[string]model.LandingStation
	Segments map[string]model.CableSegment
	Adj      map[string][]string
}

func Build(s *model.Snapshot) *Topology {
	t := &Topology{Stations: s.Stations, Segments: s.Segments, Adj: map[string][]string{}}
	for id, seg := range s.Segments {
		t.Adj[seg.FromID] = append(t.Adj[seg.FromID], id)
		t.Adj[seg.ToID] = append(t.Adj[seg.ToID], id)
	}
	return t
}
func (t *Topology) Other(segmentID, stationID string) (string, error) {
	seg, ok := t.Segments[segmentID]
	if !ok {
		return "", model.ErrNotFound
	}
	if seg.FromID == stationID {
		return seg.ToID, nil
	}
	if seg.ToID == stationID {
		return seg.FromID, nil
	}
	return "", fmt.Errorf("%w: station is not an endpoint", model.ErrInvalid)
}
func (t *Topology) Available(segmentID string, blocked map[string]bool) bool {
	seg, ok := t.Segments[segmentID]
	return ok && !blocked[segmentID] && seg.Status.Available()
}
func (t *Topology) Neighbors(stationID string, blocked map[string]bool) []string {
	out := make([]string, 0)
	for _, id := range t.Adj[stationID] {
		if t.Available(id, blocked) {
			out = append(out, id)
		}
	}
	return out
}
