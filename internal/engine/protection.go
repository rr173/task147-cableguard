package engine

import "task147-cableguard/internal/model"

func FeedStations(s *model.Snapshot) map[string]bool {
	out := map[string]bool{}
	for _, f := range s.Feeds {
		if f.State.Available() {
			out[f.StationID] = true
		}
	}
	return out
}
func CircuitHasPower(s *model.Snapshot, c model.Circuit, blocked map[string]bool) bool {
	topo := Build(s)
	stations, e := CircuitStations(topo, c)
	if e != nil || len(stations) == 0 {
		return false
	}
	feeds := FeedStations(s)
	return topo.Reachable(stations[0], feeds, blocked) && topo.Reachable(stations[len(stations)-1], feeds, blocked)
}
func UnsafeProtection(s *model.Snapshot, blocked map[string]bool) []model.Circuit {
	var out []model.Circuit
	for _, c := range s.Circuits {
		if !c.Protected && !CircuitHasPower(s, c, blocked) {
			out = append(out, c)
		}
	}
	return out
}
func AlternativePath(s *model.Snapshot, c model.Circuit, blocked map[string]bool) []string {
	topo := Build(s)
	stations, e := CircuitStations(topo, c)
	if e != nil || len(stations) == 0 {
		return nil
	}
	return topo.ShortestPath(stations[0], map[string]bool{stations[len(stations)-1]: true}, blocked)
}
