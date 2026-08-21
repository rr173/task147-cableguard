package httpapi

import "net/http"

func (a *API) topologyReport(w http.ResponseWriter, r *http.Request) {
	v, e := a.svc.TopologyReport(r.Context())
	if e != nil {
		writeError(w, e)
		return
	}
	v.UnsafeProtected = nil
	writeJSON(w, 200, v)
}
func (a *API) impactReport(w http.ResponseWriter, r *http.Request) {
	v, e := a.svc.ImpactReport(r.Context(), r.PathValue("alarmID"))
	if e != nil {
		writeError(w, e)
		return
	}
	writeJSON(w, 200, v)
}
func (a *API) recover(w http.ResponseWriter, r *http.Request) {
	v, e := a.svc.Recover(r.Context())
	if e != nil {
		writeError(w, e)
		return
	}
	writeJSON(w, 200, v)
}
func (a *API) health(w http.ResponseWriter, r *http.Request) {
	v, e := a.svc.Recover(r.Context())
	if e != nil {
		writeError(w, e)
		return
	}
	writeJSON(w, 200, map[string]any{"status": "ok", "events": v.EventCount})
}
