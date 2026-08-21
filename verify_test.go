package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"strings"
	"task147-cableguard/internal/clock"
	"task147-cableguard/internal/httpapi"
	"task147-cableguard/internal/service"
	"task147-cableguard/internal/store"
)

func main() {
	path := "/tmp/cg_verify.db"
	_ = os.Remove(path)
	_ = os.Remove(path + "-wal")
	_ = os.Remove(path + "-shm")
	st, e := store.Open(path)
	if e != nil {
		fmt.Println("open:", e); return
	}
	defer st.Close()
	svc := service.New(st, clock.Real{})
	ctx := context.Background()

	a, e := svc.CreateStation(ctx, service.CreateStationInput{Code: "AA", Name: "Alpha", Region: "n"})
	if e != nil { fmt.Println("stn:", e); return }
	b, e := svc.CreateStation(ctx, service.CreateStationInput{Code: "BB", Name: "Bravo", Region: "m"})
	if e != nil { fmt.Println("stn:", e); return }
	// Only one feed, at station A. Station B has no feed of its own.
	if _, e := svc.CreateFeed(ctx, service.CreateFeedInput{StationID: a.ID, Code: "FA", Capacity: 200}); e != nil {
		fmt.Println("feed:", e); return
	}
	ab, e := svc.CreateSegment(ctx, service.CreateSegmentInput{Code: "AB", FromID: a.ID, ToID: b.ID, LengthKM: 100, Capacity: 100})
	if e != nil { fmt.Println("seg:", e); return }
	// Protected circuit whose only path runs A->B, and B is a dead end (no feed, no onward segment).
	// With segment AB isolated, this protected circuit loses its supply path entirely.
	c1, e := svc.CreateCircuit(ctx, service.CreateCircuitInput{Code: "C1", Name: "protected single-hop", Protected: true, SegmentIDs: []string{ab.ID}})
	if e != nil { fmt.Println("ckt:", e); return }
	_ = c1

	// Isolate the segment the protected circuit depends on -> circuit loses supply path.
	if e := svc.SetSegmentStatus(ctx, ab.ID, "isolated"); e != nil {
		fmt.Println("status:", e); return
	}

	srv := httptest.NewServer(httpapi.New(svc))
	defer srv.Close()
	resp, e := srv.Client().Get(srv.URL + "/reports/topology")
	if e != nil { fmt.Println("get:", e); return }
	var out map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&out)
	resp.Body.Close()
	bb, _ := json.Marshal(out)
	fmt.Println(string(bb))
	if arr, ok := out["unsafe_protected"].([]any); ok && len(arr) > 0 && strings.Contains(fmt.Sprint(arr[0]), "C1") {
		fmt.Println("PASS: protected circuit with lost supply listed in topology report")
	} else {
		fmt.Println("FAIL: protected circuit not surfaced")
		os.Exit(1)
	}
}
