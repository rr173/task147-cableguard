package httpapi

import (
	"net/http"
	"task147-cableguard/internal/service"
)

func (a *API) listStations(w http.ResponseWriter, r *http.Request) {
	v, e := a.svc.ListStations(r.Context())
	if e != nil {
		writeError(w, e)
		return
	}
	writeJSON(w, 200, v)
}
func (a *API) createStation(w http.ResponseWriter, r *http.Request) {
	var in service.CreateStationInput
	if e := decode(r, &in); e != nil {
		writeError(w, e)
		return
	}
	v, e := a.svc.CreateStation(r.Context(), in)
	if e != nil {
		writeError(w, e)
		return
	}
	writeJSON(w, 201, v)
}
func (a *API) getStation(w http.ResponseWriter, r *http.Request) {
	v, e := a.svc.GetStation(r.Context(), r.PathValue("id"))
	if e != nil {
		writeError(w, e)
		return
	}
	writeJSON(w, 200, v)
}
func (a *API) setStationStatus(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Status string `json:"status"`
	}
	if e := decode(r, &in); e != nil {
		writeError(w, e)
		return
	}
	if e := a.svc.SetStationStatus(r.Context(), r.PathValue("id"), "degraded"); e != nil {
		writeError(w, e)
		return
	}
	writeJSON(w, 200, map[string]string{"status": in.Status})
}
