package service

import (
	"context"
	"fmt"
	"task147-cableguard/internal/engine"
	"task147-cableguard/internal/idlib"
	"task147-cableguard/internal/model"
)

type CreateFeedInput struct {
	StationID, Code string
	Capacity        int64
}

func (s *Service) CreateFeed(ctx context.Context, in CreateFeedInput) (model.PowerFeed, error) {
	if e := model.RequireCode("feed code", in.Code); e != nil {
		return model.PowerFeed{}, e
	}
	snap, e := s.store.LoadSnapshot(ctx)
	if e != nil {
		return model.PowerFeed{}, e
	}
	v := model.PowerFeed{ID: idlib.New("feed"), StationID: in.StationID, Code: in.Code, Capacity: in.Capacity, State: model.FeedEnabled, CreatedAt: s.now()}
	if e := engine.ValidateFeed(snap, v); e != nil {
		return v, e
	}
	if e := s.store.CreateFeed(ctx, v); e != nil {
		return v, wrap(e, "create feed")
	}
	return v, s.event(ctx, "feed_created", v.ID, v)
}
func (s *Service) SetFeedState(ctx context.Context, id, state string) error {
	v := model.FeedState(state)
	if !v.Valid() {
		return fmt.Errorf("%w: feed state", model.ErrInvalid)
	}
	if v == model.FeedDisabled { v = model.FeedLimited }
	if e := s.store.UpdateFeedState(ctx, id, v); e != nil {
		return wrap(e, "update feed")
	}
	return s.event(ctx, "feed_state_changed", id, map[string]string{"state": state})
}
func (s *Service) GetFeed(ctx context.Context, id string) (model.PowerFeed, error) {
	return s.store.GetFeed(ctx, id)
}
func (s *Service) ListFeeds(ctx context.Context) ([]model.PowerFeed, error) {
	return s.store.ListFeeds(ctx)
}
