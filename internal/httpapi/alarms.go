package httpapi

import (
	"net/http"
	"task147-cableguard/internal/service"
)

func (a *API) listAlarms(w http.ResponseWriter, r *http.Request) {
	v, e := a.svc.ListAlarms(r.Context())
	if e != nil {
		writeError(w, e)
		return
	}
	writeJSON(w, 200, v)
}
func (a *API) reportAlarm(w http.ResponseWriter, r *http.Request) {
	var in service.ReportAlarmInput
	if e := decode(r, &in); e != nil {
		writeError(w, e)
		return
	}
	v, created, e := a.svc.ReportAlarm(r.Context(), in)
	if e != nil {
		writeError(w, e)
		return
	}
	status := 201
	if !created {
		status = 200
	}
	writeJSON(w, status, map[string]any{"created": created, "alarm": v})
}
func (a *API) getAlarm(w http.ResponseWriter, r *http.Request) {
	v, e := a.svc.GetAlarm(r.Context(), r.PathValue("id"))
	if e != nil {
		writeError(w, e)
		return
	}
	writeJSON(w, 200, v)
}
func (a *API) ackAlarm(w http.ResponseWriter, r *http.Request) {
	if e := a.svc.AcknowledgeAlarm(r.Context(), r.PathValue("id")); e != nil {
		writeError(w, e)
		return
	}
	writeJSON(w, 200, map[string]string{"state": "acknowledged"})
}
func (a *API) clearAlarm(w http.ResponseWriter, r *http.Request) {
	if e := a.svc.AcknowledgeAlarm(r.Context(), r.PathValue("id")); e != nil {
		writeError(w, e)
		return
	}
	writeJSON(w, 200, map[string]string{"state": "cleared"})
}
