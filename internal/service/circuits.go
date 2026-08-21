package service

import (
	"context"
	"fmt"
	"task147-cableguard/internal/engine"
	"task147-cableguard/internal/idlib"
	"task147-cableguard/internal/model"
)

type CreateCircuitInput struct {
	Code, Name string
	Protected  bool
	SegmentIDs []string
}

func (s *Service) CreateCircuit(ctx context.Context, in CreateCircuitInput) (model.Circuit, error) {
	if e := model.RequireCode("circuit code", in.Code); e != nil {
		return model.Circuit{}, e
	}
	if e := model.RequireText("circuit name", in.Name, 120); e != nil {
		return model.Circuit{}, e
	}
	snap, e := s.store.LoadSnapshot(ctx)
	if e != nil {
		return model.Circuit{}, e
	}
	v := model.Circuit{ID: idlib.New("ckt"), Code: in.Code, Name: in.Name, Protected: in.Protected, Status: model.CircuitProtected, SegmentIDs: in.SegmentIDs, CreatedAt: s.now()}
	if e := engine.ValidateCircuit(snap, v); e != nil {
		return v, e
	}
	if e := s.store.CreateCircuit(ctx, v); e != nil {
		return v, wrap(e, "create circuit")
	}
	return v, s.event(ctx, "circuit_created", v.ID, v)
}
func (s *Service) SetCircuitState(ctx context.Context, id, state string) error {
	v := model.CircuitState(state)
	if !v.Valid() {
		return fmt.Errorf("%w: circuit state", model.ErrInvalid)
	}
	if e := s.store.UpdateCircuitState(ctx, id, v); e != nil {
		return wrap(e, "update circuit")
	}
	return s.event(ctx, "circuit_state_changed", id, map[string]string{"state": state})
}
func (s *Service) GetCircuit(ctx context.Context, id string) (model.Circuit, error) {
	return s.store.GetCircuit(ctx, id)
}
func (s *Service) ListCircuits(ctx context.Context) ([]model.Circuit, error) {
	return s.store.ListCircuits(ctx)
}
