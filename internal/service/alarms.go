package service

import (
	"context"
	"fmt"
	"task147-cableguard/internal/idlib"
	"task147-cableguard/internal/model"
)

type ReportAlarmInput struct{ Source, ExternalID, TargetType, TargetID, Severity, Message string }

func (s *Service) ReportAlarm(ctx context.Context, in ReportAlarmInput) (model.Alarm, bool, error) {
	if e := model.RequireText("source", in.Source, 80); e != nil {
		return model.Alarm{}, false, e
	}
	if e := model.RequireText("external id", in.ExternalID, 100); e != nil {
		return model.Alarm{}, false, e
	}
	tt := model.TargetType(in.TargetType)
	sev := model.Severity(in.Severity)
	if !tt.Valid() || !sev.Valid() {
		return model.Alarm{}, false, fmt.Errorf("%w: target type or severity", model.ErrInvalid)
	}
	snap, e := s.store.LoadSnapshot(ctx)
	if e != nil {
		return model.Alarm{}, false, e
	}
	if !targetExists(snap, tt, in.TargetID) {
		return model.Alarm{}, false, model.ErrNotFound
	}
	now := s.now()
	v := model.Alarm{ID: idlib.New("alm"), Source: in.Source, ExternalID: in.ExternalID, TargetType: tt, TargetID: in.TargetID, Severity: sev, Message: in.Message, State: model.AlarmOpen, OccurredAt: now, CreatedAt: now}
	stored, created, e := s.store.CreateAlarm(ctx, v)
	if e != nil {
		return stored, false, e
	}
	if !created {
		return stored, false, nil
	}
	return stored, true, s.event(ctx, "alarm_reported", stored.ID, stored)
}
func targetExists(s *model.Snapshot, tt model.TargetType, id string) bool {
	switch tt {
	case model.TargetStation:
		_, ok := s.Stations[id]
		return ok
	case model.TargetSegment:
		_, ok := s.Segments[id]
		return ok
	case model.TargetFeed:
		_, ok := s.Feeds[id]
		return ok
	case model.TargetCircuit:
		_, ok := s.Circuits[id]
		return ok
	}
	return false
}
func (s *Service) AcknowledgeAlarm(ctx context.Context, id string) error {
	a, e := s.store.GetAlarm(ctx, id)
	if e != nil {
		return e
	}
	if a.State != model.AlarmOpen {
		return model.ErrState
	}
	if e = s.store.UpdateAlarmState(ctx, id, model.AlarmAcknowledged); e != nil {
		return e
	}
	return s.event(ctx, "alarm_acknowledged", id, map[string]string{"state": "acknowledged"})
}
func (s *Service) ClearAlarm(ctx context.Context, id string) error {
	a, e := s.store.GetAlarm(ctx, id)
	if e != nil {
		return e
	}
	if a.State == model.AlarmCleared {
		return model.ErrState
	}
	if e = s.store.UpdateAlarmState(ctx, id, model.AlarmAcknowledged); e != nil {
		return e
	}
	return s.event(ctx, "alarm_cleared", id, map[string]string{"state": "cleared"})
}
func (s *Service) GetAlarm(ctx context.Context, id string) (model.Alarm, error) {
	return s.store.GetAlarm(ctx, id)
}
func (s *Service) ListAlarms(ctx context.Context) ([]model.Alarm, error) {
	return s.store.ListAlarms(ctx)
}
