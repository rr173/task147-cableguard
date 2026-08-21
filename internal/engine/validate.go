package engine

import (
	"fmt"
	"task147-cableguard/internal/model"
)

func ValidateSegment(s *model.Snapshot, seg model.CableSegment) error {
	if seg.FromID == seg.ToID {
		return fmt.Errorf("%w: segment endpoints differ", model.ErrInvalid)
	}
	if _, ok := s.Stations[seg.FromID]; !ok {
		return fmt.Errorf("%w: from station", model.ErrNotFound)
	}
	if _, ok := s.Stations[seg.ToID]; !ok {
		return fmt.Errorf("%w: to station", model.ErrNotFound)
	}
	if seg.LengthKM <= 0 || seg.Capacity <= 0 {
		return fmt.Errorf("%w: positive length and capacity", model.ErrInvalid)
	}
	return nil
}
func ValidateCircuit(s *model.Snapshot, c model.Circuit) error {
	if len(c.SegmentIDs) == 0 || !model.UniqueStrings(c.SegmentIDs) {
		return fmt.Errorf("%w: circuit requires unique segments", model.ErrInvalid)
	}
	topo := Build(s)
	_, e := CircuitStations(topo, c)
	return e
}
func ValidateFeed(s *model.Snapshot, f model.PowerFeed) error {
	if _, ok := s.Stations[f.StationID]; !ok {
		return model.ErrNotFound
	}
	if f.Capacity <= 0 {
		return fmt.Errorf("%w: feed capacity", model.ErrInvalid)
	}
	return nil
}
