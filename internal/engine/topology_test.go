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

func TestDisabledFeedLosesPower(t *testing.T) {
	snap := &model.Snapshot{
		Stations: map[string]model.LandingStation{"a": {ID: "a"}, "b": {ID: "b"}},
		Segments: map[string]model.CableSegment{"ab": {ID: "ab", FromID: "a", ToID: "b", Status: model.SegmentHealthy}},
		Feeds:    map[string]model.PowerFeed{"fa": {ID: "fa", StationID: "a", State: model.FeedDisabled}},
		Circuits: map[string]model.Circuit{"c1": {ID: "c1", Protected: true, SegmentIDs: []string{"ab"}}},
		Alarms:   map[string]model.Alarm{}, Plans: map[string]model.IsolationPlan{},
	}
	c := snap.Circuits["c1"]
	if CircuitHasPower(snap, c, map[string]bool{}) {
		t.Fatal("disabled feed still counted as supply")
	}
	unsafe := UnsafeProtection(snap, map[string]bool{})
	if len(unsafe) != 1 || unsafe[0].ID != "c1" {
		t.Fatalf("expected c1 flagged unsafe, got %+v", unsafe)
	}
	snap.Feeds["fa"] = model.PowerFeed{ID: "fa", StationID: "a", State: model.FeedEnabled}
	if !CircuitHasPower(snap, c, map[string]bool{}) {
		t.Fatal("enabled feed should supply circuit")
	}
	if len(UnsafeProtection(snap, map[string]bool{})) != 0 {
		t.Fatal("enabled feed should not flag circuit unsafe")
	}
}
