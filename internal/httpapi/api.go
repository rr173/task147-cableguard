package httpapi

import (
	"net/http"
	"task147-cableguard/internal/service"
	"task147-cableguard/internal/webui"
)

type API struct {
	svc *service.Service
	mux *http.ServeMux
}

func New(s *service.Service) *API {
	a := &API{svc: s, mux: http.NewServeMux()}
	a.mux.Handle("GET /", webui.Handler())
	a.routes()
	return a
}
func (a *API) ServeHTTP(w http.ResponseWriter, r *http.Request) { a.mux.ServeHTTP(w, r) }
