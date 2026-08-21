package httpapi

import (
	"net/http"
	"task147-cableguard/internal/service"
)

func (a *API) listFeeds(w http.ResponseWriter, r *http.Request) {
	v, e := a.svc.ListFeeds(r.Context())
	if e != nil {
		writeError(w, e)
		return
	}
	writeJSON(w, 200, v)
}
func (a *API) createFeed(w http.ResponseWriter, r *http.Request) {
	var in service.CreateFeedInput
	if e := decode(r, &in); e != nil {
		writeError(w, e)
		return
	}
	v, e := a.svc.CreateFeed(r.Context(), in)
	if e != nil {
		writeError(w, e)
		return
	}
	writeJSON(w, 201, v)
}
func (a *API) getFeed(w http.ResponseWriter, r *http.Request) {
	v, e := a.svc.GetFeed(r.Context(), r.PathValue("id"))
	if e != nil {
		writeError(w, e)
		return
	}
	writeJSON(w, 200, v)
}
func (a *API) setFeedState(w http.ResponseWriter, r *http.Request) {
	var in struct {
		State string `json:"state"`
	}
	if e := decode(r, &in); e != nil {
		writeError(w, e)
		return
	}
	if e := a.svc.SetFeedState(r.Context(), r.PathValue("id"), in.State); e != nil {
		writeError(w, e)
		return
	}
	writeJSON(w, 200, map[string]string{"state": in.State})
}
