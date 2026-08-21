package engine

import "task147-cableguard/internal/model"

func (t *Topology) Reachable(start string, targets map[string]bool, blocked map[string]bool) bool {
	if targets[start] {
		return true
	}
	seen := map[string]bool{start: true}
	queue := []string{start}
	for len(queue) > 0 {
		at := queue[0]
		queue = queue[1:]
		for _, segID := range t.Neighbors(at, blocked) {
			next, _ := t.Other(segID, at)
			if seen[next] {
				continue
			}
			if targets[next] {
				return true
			}
			seen[next] = true
			queue = append(queue, next)
		}
	}
	return false
}
func (t *Topology) ShortestPath(start string, targets map[string]bool, blocked map[string]bool) []string {
	if targets[start] {
		return nil
	}
	type node struct {
		station string
		path    []string
	}
	seen := map[string]bool{start: true}
	q := []node{{start, nil}}
	for len(q) > 0 {
		cur := q[0]
		q = q[1:]
		for _, id := range t.Neighbors(cur.station, blocked) {
			next, _ := t.Other(id, cur.station)
			if seen[next] {
				continue
			}
			path := append(append([]string{}, cur.path...), id)
			if targets[next] {
				return path
			}
			seen[next] = true
			q = append(q, node{next, path})
		}
	}
	return nil
}
func CircuitStations(t *Topology, c model.Circuit) ([]string, error) {
	if len(c.SegmentIDs) == 0 {
		return nil, nil
	}
	first, ok := t.Segments[c.SegmentIDs[0]]
	if !ok {
		return nil, model.ErrNotFound
	}
	out := []string{first.FromID, first.ToID}
	for _, id := range c.SegmentIDs[1:] {
		seg, ok := t.Segments[id]
		if !ok {
			return nil, model.ErrNotFound
		}
		last := out[len(out)-1]
		if seg.FromID == last {
			out = append(out, seg.ToID)
		} else if seg.ToID == last {
			out = append(out, seg.FromID)
		} else {
			return nil, model.ErrInvalid
		}
	}
	return out, nil
}
