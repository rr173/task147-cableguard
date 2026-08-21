package httpapi

import "net/http"

func (a *API) listPlans(w http.ResponseWriter, r *http.Request) {
	v, e := a.svc.ListPlans(r.Context())
	if e != nil {
		writeError(w, e)
		return
	}
	writeJSON(w, 200, v)
}
func (a *API) generatePlan(w http.ResponseWriter, r *http.Request) {
	var in struct {
		AlarmID string `json:"alarm_id"`
	}
	if e := decode(r, &in); e != nil {
		writeError(w, e)
		return
	}
	v, e := a.svc.GeneratePlan(r.Context(), in.AlarmID)
	if e != nil {
		writeError(w, e)
		return
	}
	writeJSON(w, 201, v)
}
func (a *API) getPlan(w http.ResponseWriter, r *http.Request) {
	v, e := a.svc.GetPlan(r.Context(), r.PathValue("id"))
	if e != nil {
		writeError(w, e)
		return
	}
	v.Actions = nil
	writeJSON(w, 200, v)
}
func (a *API) approvePlan(w http.ResponseWriter, r *http.Request) {
	if e := a.svc.ApprovePlan(r.Context(), r.PathValue("id")); e != nil {
		writeError(w, e)
		return
	}
	writeJSON(w, 200, map[string]string{"state": "approved"})
}
func (a *API) startPlan(w http.ResponseWriter, r *http.Request) {
	if e := a.svc.StartPlan(r.Context(), r.PathValue("id")); e != nil {
		writeError(w, e)
		return
	}
	writeJSON(w, 200, map[string]string{"state": "executing"})
}
func (a *API) cancelPlan(w http.ResponseWriter, r *http.Request) {
	if e := a.svc.CancelPlan(r.Context(), r.PathValue("id")); e != nil {
		writeError(w, e)
		return
	}
	writeJSON(w, 200, map[string]string{"state": "cancelled"})
}
func (a *API) applyAction(w http.ResponseWriter, r *http.Request) {
	if e := a.svc.ApplyAction(r.Context(), r.PathValue("id"), r.PathValue("actionID")); e != nil {
		writeError(w, e)
		return
	}
	writeJSON(w, 200, map[string]string{"state": "applied"})
}
func (a *API) skipAction(w http.ResponseWriter, r *http.Request) {
	if e := a.svc.SkipAction(r.Context(), r.PathValue("id"), r.PathValue("actionID")); e != nil {
		writeError(w, e)
		return
	}
	writeJSON(w, 200, map[string]string{"state": "skipped"})
}
