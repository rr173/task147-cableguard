package selfcheck

import (
	"context"
	"task147-cableguard/internal/service"
)

type ids struct{ a, b, c, ab, bc, ca string }

func seed(ctx context.Context, svc *service.Service) (ids, error) {
	a, e := svc.CreateStation(ctx, service.CreateStationInput{Code: "AA", Name: "Alpha", Region: "north"})
	if e != nil {
		return ids{}, e
	}
	b, e := svc.CreateStation(ctx, service.CreateStationInput{Code: "BB", Name: "Bravo", Region: "mid"})
	if e != nil {
		return ids{}, e
	}
	c, e := svc.CreateStation(ctx, service.CreateStationInput{Code: "CC", Name: "Charlie", Region: "south"})
	if e != nil {
		return ids{}, e
	}
	if _, e = svc.CreateFeed(ctx, service.CreateFeedInput{StationID: a.ID, Code: "FA", Capacity: 200}); e != nil {
		return ids{}, e
	}
	if _, e = svc.CreateFeed(ctx, service.CreateFeedInput{StationID: c.ID, Code: "FC", Capacity: 200}); e != nil {
		return ids{}, e
	}
	ab, e := svc.CreateSegment(ctx, service.CreateSegmentInput{Code: "AB", FromID: a.ID, ToID: b.ID, LengthKM: 100, Capacity: 100})
	if e != nil {
		return ids{}, e
	}
	bc, e := svc.CreateSegment(ctx, service.CreateSegmentInput{Code: "BC", FromID: b.ID, ToID: c.ID, LengthKM: 100, Capacity: 100})
	if e != nil {
		return ids{}, e
	}
	ca, e := svc.CreateSegment(ctx, service.CreateSegmentInput{Code: "CA", FromID: c.ID, ToID: a.ID, LengthKM: 150, Capacity: 100})
	if e != nil {
		return ids{}, e
	}
	if _, e = svc.CreateCircuit(ctx, service.CreateCircuitInput{Code: "C1", Name: "Alpha to Charlie protected", Protected: true, SegmentIDs: []string{ab.ID, bc.ID}}); e != nil {
		return ids{}, e
	}
	return ids{a: a.ID, b: b.ID, c: c.ID, ab: ab.ID, bc: bc.ID, ca: ca.ID}, nil
}
