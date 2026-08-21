package engine

import "task147-cableguard/internal/model"

type Impact struct {
	Affected        []model.Circuit
	ProtectedAtRisk []model.Circuit
	Blocked         map[string]bool
}

func Analyze(s *model.Snapshot, alarm model.Alarm) Impact {
	blocked := map[string]bool{}
	if alarm.TargetType == model.TargetStation {
		blocked[alarm.TargetID] = true
	}
	out := Impact{Blocked: blocked}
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
