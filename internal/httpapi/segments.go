package httpapi

import (
	"net/http"
	"task147-cableguard/internal/service"
)

func (a *API) listSegments(w http.ResponseWriter, r *http.Request) {
	v, e := a.svc.ListSegments(r.Context())
	if e != nil {
		writeError(w, e)
		return
	}
	writeJSON(w, 200, v)
}
func (a *API) createSegment(w http.ResponseWriter, r *http.Request) {
	var in service.CreateSegmentInput
	if e := decode(r, &in); e != nil {
		writeError(w, e)
		return
	}
	v, e := a.svc.CreateSegment(r.Context(), in)
	if e != nil {
		writeError(w, e)
		return
	}
	writeJSON(w, 201, v)
}
func (a *API) getSegment(w http.ResponseWriter, r *http.Request) {
	v, e := a.svc.GetSegment(r.Context(), r.PathValue("id"))
	if e != nil {
		writeError(w, e)
		return
	}
	writeJSON(w, 200, v)
}
func (a *API) setSegmentStatus(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Status string `json:"status"`
	}
	if e := decode(r, &in); e != nil {
		writeError(w, e)
		return
	}
	if e := a.svc.SetSegmentStatus(r.Context(), r.PathValue("id"), in.Status); e != nil {
		writeError(w, e)
		return
	}
	writeJSON(w, 200, map[string]string{"status": in.Status})
}
