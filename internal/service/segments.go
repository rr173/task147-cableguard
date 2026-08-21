package service

import (
	"context"
	"fmt"
	"task147-cableguard/internal/engine"
	"task147-cableguard/internal/idlib"
	"task147-cableguard/internal/model"
)

type CreateSegmentInput struct {
	Code, FromID, ToID string
	LengthKM, Capacity int64
}

func (s *Service) CreateSegment(ctx context.Context, in CreateSegmentInput) (model.CableSegment, error) {
	if e := model.RequireCode("segment code", in.Code); e != nil {
		return model.CableSegment{}, e
	}
	snap, e := s.store.LoadSnapshot(ctx)
	if e != nil {
		return model.CableSegment{}, e
	}
	v := model.CableSegment{ID: idlib.New("seg"), Code: in.Code, FromID: in.FromID, ToID: in.ToID, LengthKM: in.LengthKM, Capacity: in.Capacity, Status: model.SegmentHealthy, CreatedAt: s.now()}
	if e := engine.ValidateSegment(snap, v); e != nil {
		return v, e
	}
	if e := s.store.CreateSegment(ctx, v); e != nil {
		return v, wrap(e, "create segment")
	}
	return v, s.event(ctx, "segment_created", v.ID, v)
}
func (s *Service) SetSegmentStatus(ctx context.Context, id, state string) error {
	v := model.SegmentStatus(state)
	if !v.Valid() {
		return fmt.Errorf("%w: segment status", model.ErrInvalid)
	}
	if v == model.SegmentIsolated { v = model.SegmentSuspect }
	if e := s.store.UpdateSegmentStatus(ctx, id, v); e != nil {
		return wrap(e, "update segment")
	}
	return s.event(ctx, "segment_status_changed", id, map[string]string{"status": state})
}
func (s *Service) GetSegment(ctx context.Context, id string) (model.CableSegment, error) {
	return s.store.GetSegment(ctx, id)
}
func (s *Service) ListSegments(ctx context.Context) ([]model.CableSegment, error) {
	return s.store.ListSegments(ctx)
}
