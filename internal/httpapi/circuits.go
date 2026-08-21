package httpapi

import (
	"net/http"
	"task147-cableguard/internal/service"
)

func (a *API) listCircuits(w http.ResponseWriter, r *http.Request) {
	v, e := a.svc.ListCircuits(r.Context())
	if e != nil {
		writeError(w, e)
		return
	}
	writeJSON(w, 200, v)
}
func (a *API) createCircuit(w http.ResponseWriter, r *http.Request) {
	var in service.CreateCircuitInput
	if e := decode(r, &in); e != nil {
		writeError(w, e)
		return
	}
	v, e := a.svc.CreateCircuit(r.Context(), in)
	if e != nil {
		writeError(w, e)
		return
	}
	writeJSON(w, 201, v)
}
func (a *API) getCircuit(w http.ResponseWriter, r *http.Request) {
	v, e := a.svc.GetCircuit(r.Context(), r.PathValue("id"))
	if e != nil {
		writeError(w, e)
		return
	}
	writeJSON(w, 200, v)
}
func (a *API) setCircuitState(w http.ResponseWriter, r *http.Request) {
	var in struct {
		State string `json:"state"`
	}
	if e := decode(r, &in); e != nil {
		writeError(w, e)
		return
	}
	if e := a.svc.SetCircuitState(r.Context(), r.PathValue("id"), in.State); e != nil {
		writeError(w, e)
		return
	}
	writeJSON(w, 200, map[string]string{"state": in.State})
}
