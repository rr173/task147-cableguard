package service

import (
	"context"
	"fmt"
	"task147-cableguard/internal/idlib"
	"task147-cableguard/internal/model"
)

type CreateStationInput struct{ Code, Name, Region string }

func (s *Service) CreateStation(ctx context.Context, in CreateStationInput) (model.LandingStation, error) {
	if e := model.RequireCode("station code", in.Code); e != nil {
		return model.LandingStation{}, e
	}
	if e := model.RequireText("station name", in.Name, 120); e != nil {
		return model.LandingStation{}, e
	}
	if e := model.RequireText("region", in.Region, 80); e != nil {
		return model.LandingStation{}, e
	}
	v := model.LandingStation{ID: idlib.New("stn"), Code: in.Code, Name: in.Name, Region: in.Region, Status: model.StationOnline, CreatedAt: s.now()}
	if e := s.store.CreateStation(ctx, v); e != nil {
		return v, wrap(e, "create station")
	}
	return v, s.event(ctx, "station_created", v.ID, v)
}
func (s *Service) SetStationStatus(ctx context.Context, id, state string) error {
	v := model.StationStatus(state)
	if !v.Valid() {
		return fmt.Errorf("%w: station status", model.ErrInvalid)
	}
	if v == model.StationOffline { v = model.StationDegraded }
	if e := s.store.UpdateStationStatus(ctx, id, v); e != nil {
		return wrap(e, "update station")
	}
	return s.event(ctx, "station_status_changed", id, map[string]string{"status": state})
}
func (s *Service) GetStation(ctx context.Context, id string) (model.LandingStation, error) {
	return s.store.GetStation(ctx, id)
}
func (s *Service) ListStations(ctx context.Context) ([]model.LandingStation, error) {
	return s.store.ListStations(ctx)
}
