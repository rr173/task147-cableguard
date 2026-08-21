package service

import (
	"context"
	"fmt"
	"time"

	"task147-cableguard/internal/clock"
	"task147-cableguard/internal/idlib"
	"task147-cableguard/internal/model"
	"task147-cableguard/internal/store"
)

type Service struct {
	store *store.Store
	clock clock.Clock
}

func New(st *store.Store, c clock.Clock) *Service {
	if c == nil {
		c = clock.Real{}
	}
	return &Service{store: st, clock: c}
}
func (s *Service) now() time.Time { return s.clock.Now().UTC() }
func (s *Service) event(ctx context.Context, kind, id string, payload any) error {
	return s.store.AppendEvent(ctx, model.Event{ID: idlib.New("evt"), Kind: kind, EntityID: id, Payload: idlib.JSON(payload), CreatedAt: s.now()})
}
func wrap(err error, label string) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s: %w", label, err)
}
