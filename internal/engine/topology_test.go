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

// TestIsolatedSegmentBlocksProtection guards against the regression where an
// isolated segment was still treated as a passable link, so a protected
// circuit whose only feed path crosses that segment kept being reported as
// powered and its protection risk was never surfaced.
func TestIsolatedSegmentBlocksProtection(t *testing.T) {
	// Chain: station a --ab--> b --bc--> c. Feed lives only at c, so the
	// protected circuit a--ab-->b--bc-->c depends on segment bc for power.
	snap := &model.Snapshot{
		Stations: map[string]model.LandingStation{"a": {ID: "a"}, "b": {ID: "b"}, "c": {ID: "c"}},
		Segments: map[string]model.CableSegment{
			"ab": {ID: "ab", FromID: "a", ToID: "b", Status: model.SegmentHealthy},
			"bc": {ID: "bc", FromID: "b", ToID: "c", Status: model.SegmentHealthy},
		},
		Feeds:    map[string]model.PowerFeed{"fc": {ID: "fc", StationID: "c", State: model.FeedEnabled}},
		Circuits: map[string]model.Circuit{"c1": {ID: "c1", Protected: true, SegmentIDs: []string{"ab", "bc"}}},
		Alarms:   map[string]model.Alarm{},
		Plans:    map[string]model.IsolationPlan{},
	}
	blocked := map[string]bool{} // no in-progress isolation; isolation is reflected in segment status

	// Sanity: with bc healthy the protected circuit is powered.
	if len(UnsafeProtection(snap, blocked)) != 0 {
		t.Fatal("healthy circuit should be powered")
	}

	// After bc is isolated, the only feed path is severed and the circuit
	// must lose supply regardless of any blocked map.
	seg := snap.Segments["bc"]
	seg.Status = model.SegmentIsolated
	snap.Segments["bc"] = seg
	unsafe := UnsafeProtection(snap, blocked)
	if len(unsafe) != 1 || unsafe[0].ID != "c1" {
		t.Fatalf("expected isolated bc to trip protection risk, got %+v", unsafe)
	}
}
