package engine

import (
	"task147-cableguard/internal/model"
	"testing"
)

func TestReachableHonorsBlockedSegment(t *testing.T) {
	snap := &model.Snapshot{Stations: map[string]model.LandingStation{"a": {ID: "a"}, "b": {ID: "b"}, "c": {ID: "c"}}, Segments: map[string]model.CableSegment{"ab": {ID: "ab", FromID: "a", ToID: "b", Status: model.SegmentHealthy}, "bc": {ID: "bc", FromID: "b", ToID: "c", Status: model.SegmentHealthy}}, Feeds: map[string]model.PowerFeed{}, Circuits: map[string]model.Circuit{}, Alarms: map[string]model.Alarm{}, Plans: map[string]model.IsolationPlan{}}
	topo := Build(snap)
	if !topo.Reachable("a", map[string]bool{"c": true}, map[string]bool{}) {
		t.Fatal("expected path")
	}
	if topo.Reachable("a", map[string]bool{"c": true}, map[string]bool{"bc": true}) {
		t.Fatal("blocked path was reachable")
	}
}
