package engine

import "task147-cableguard/internal/model"

type Impact struct {
	Affected        []model.Circuit
	ProtectedAtRisk []model.Circuit
	Blocked         map[string]bool
}

// BlockedAssets returns the assets a reroute or supply check must treat as
// unavailable for the given alarm: the faulted station for a station alarm
// (which becomes an unreachable node) plus the faulted segment for a segment
// alarm (which is still marked healthy until isolation is applied, so it must
// be excluded explicitly or AlternativePath would route straight through it).
func BlockedAssets(s *model.Snapshot, alarm model.Alarm) map[string]bool {
	blocked := map[string]bool{}
	switch alarm.TargetType {
	case model.TargetStation:
		blocked[alarm.TargetID] = true
		for _, seg := range s.Segments {
			if seg.FromID == alarm.TargetID || seg.ToID == alarm.TargetID {
				blocked[seg.ID] = true
			}
		}
	case model.TargetSegment:
		blocked[alarm.TargetID] = true
	}
	return blocked
}

func Analyze(s *model.Snapshot, alarm model.Alarm) Impact {
	out := Impact{Blocked: BlockedAssets(s, alarm)}
	for _, c := range s.Circuits {
		affected := false
		if alarm.TargetType == model.TargetSegment {
			for _, id := range c.SegmentIDs {
				if id == alarm.TargetID {
					affected = true
					break
				}
			}
		}
		if alarm.TargetType == model.TargetStation {
			topo := Build(s)
			stations, e := CircuitStations(topo, c)
			if e == nil {
				for _, id := range stations {
					if id == alarm.TargetID {
						affected = true
					}
				}
			}
		}
		if affected {
			out.Affected = append(out.Affected, c)
			if c.Protected {
				out.ProtectedAtRisk = append(out.ProtectedAtRisk, c)
			}
		}
	}
	return out
}
func SeverityRisk(alarm model.Alarm, impact Impact) int64 {
	return alarm.Severity.Weight() + int64(len(impact.Affected))*15 + int64(len(impact.ProtectedAtRisk))*80
}
