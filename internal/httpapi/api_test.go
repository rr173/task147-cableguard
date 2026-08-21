package httpapi

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"task147-cableguard/internal/clock"
	"task147-cableguard/internal/service"
	"task147-cableguard/internal/store"
	"testing"
)

func TestHealthEndpoint(t *testing.T) {
	st, e := store.Open(filepath.Join(t.TempDir(), "api.db"))
	if e != nil {
		t.Fatal(e)
	}
	defer st.Close()
	rr := httptest.NewRecorder()
	New(service.New(st, clock.Real{})).ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/health", nil))
	if rr.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rr.Code, rr.Body.String())
	}
}
