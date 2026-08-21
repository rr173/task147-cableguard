package service

import (
	"context"
	"task147-cableguard/internal/engine"
	"task147-cableguard/internal/model"
)

type RecoveryReport struct {
	OpenPlans      int      `json:"open_plans"`
	UnsafeCircuits []string `json:"unsafe_circuits"`
	EventCount     int      `json:"event_count"`
}

func (s *Service) Recover(ctx context.Context) (RecoveryReport, error) {
	snap, e := s.store.LoadSnapshot(ctx)
	if e != nil {
		return RecoveryReport{}, e
	}
	report := RecoveryReport{EventCount: len(snap.Events)}
	for _, p := range snap.Plans {
		if p.State == model.PlanDraft {
			report.OpenPlans++
		}
	}
	for _, c := range engine.UnsafeProtection(snap, map[string]bool{}) {
		report.UnsafeCircuits = append(report.UnsafeCircuits, c.ID)
	}
	return report, nil
}
func (s *Service) Snapshot(ctx context.Context) (*model.Snapshot, error) {
	return s.store.LoadSnapshot(ctx)
}
