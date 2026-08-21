package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"task147-cableguard/internal/clock"
	"task147-cableguard/internal/model"
	"task147-cableguard/internal/service"
	"task147-cableguard/internal/store"
	"testing"
)

func TestBug03_TopologyReportListsUnsafeProtectedCircuit(t *testing.T) {
	ctx := context.Background(); st, err := store.Open(filepath.Join(t.TempDir(), "bug03.db")); if err != nil { t.Fatal(err) }; defer st.Close()
	svc := service.New(st, clock.Real{})
	a, err := svc.CreateStation(ctx, service.CreateStationInput{Code: "AA", Name: "Alpha", Region: "north"}); if err != nil { t.Fatal(err) }
	b, err := svc.CreateStation(ctx, service.CreateStationInput{Code: "BB", Name: "Bravo", Region: "south"}); if err != nil { t.Fatal(err) }
	seg, err := svc.CreateSegment(ctx, service.CreateSegmentInput{Code: "AB", FromID: a.ID, ToID: b.ID, LengthKM: 10, Capacity: 20}); if err != nil { t.Fatal(err) }
	if _, err = svc.CreateCircuit(ctx, service.CreateCircuitInput{Code: "SAFE-AB", Name: "Protected AB", Protected: true, SegmentIDs: []string{seg.ID}}); err != nil { t.Fatal(err) }
	rr := httptest.NewRecorder(); New(svc).ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/reports/topology", nil))
	if rr.Code != http.StatusOK { t.Fatalf("status=%d body=%s", rr.Code, rr.Body.String()) }
	var got service.TopologyReport
	if err = json.NewDecoder(rr.Body).Decode(&got); err != nil { t.Fatal(err) }
	if len(got.UnsafeProtected) != 1 || got.UnsafeProtected[0] != "SAFE-AB" { t.Fatalf("unsafe protected circuit was omitted: %+v", got.UnsafeProtected) }
	_ = model.CircuitProtected
}
