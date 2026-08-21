package selfcheck

import (
	"context"
	"fmt"
	"net/http/httptest"
	"os"
	"task147-cableguard/internal/clock"
	"task147-cableguard/internal/httpapi"
	"task147-cableguard/internal/service"
	"task147-cableguard/internal/store"
)

func Run(path string) (string, error) {
	_ = os.Remove(path)
	_ = os.Remove(path + "-wal")
	_ = os.Remove(path + "-shm")
	st, e := store.Open(path)
	if e != nil {
		return "", e
	}
	defer st.Close()
	svc := service.New(st, clock.Real{})
	ctx := context.Background()
	ids, e := seed(ctx, svc)
	if e != nil {
		return "seed failed", e
	}
	alarm, created, e := svc.ReportAlarm(ctx, service.ReportAlarmInput{Source: "otdr", ExternalID: "fault-bc", TargetType: "segment", TargetID: ids.bc, Severity: "critical", Message: "loss beyond limit"})
	if e != nil || !created {
		return "alarm failed", fmt.Errorf("%v", e)
	}
	_, created, e = svc.ReportAlarm(ctx, service.ReportAlarmInput{Source: "otdr", ExternalID: "fault-bc", TargetType: "segment", TargetID: ids.bc, Severity: "critical", Message: "duplicate"})
	if e != nil || created {
		return "idempotency failed", fmt.Errorf("duplicate created=%v err=%v", created, e)
	}
	plan, e := svc.GeneratePlan(ctx, alarm.ID)
	if e != nil {
		return "plan failed", e
	}
	if e = svc.ApprovePlan(ctx, plan.ID); e != nil {
		return "approve failed", e
	}
	if e = svc.StartPlan(ctx, plan.ID); e != nil {
		return "start failed", e
	}
	for _, a := range plan.Actions {
		if e = svc.ApplyAction(ctx, plan.ID, a.ID); e != nil {
			return "apply failed", e
		}
	}
	report, e := svc.Recover(ctx)
	if e != nil {
		return "recover failed", e
	}
	if report.EventCount < 8 {
		return "event count failed", fmt.Errorf("events=%d", report.EventCount)
	}
	server := httptest.NewServer(httpapi.New(svc))
	defer server.Close()
	if response, err := server.Client().Get(server.URL + "/"); err != nil || response.StatusCode != 200 {
		return "page check failed", fmt.Errorf("page response=%v err=%v", response, err)
	} else {
		response.Body.Close()
	}
	if response, err := server.Client().Get(server.URL + "/reports/topology"); err != nil || response.StatusCode != 200 {
		return "api check failed", fmt.Errorf("api response=%v err=%v", response, err)
	} else {
		response.Body.Close()
	}
	return fmt.Sprintf("stations=3 circuits=1 plan=%s events=%d", plan.ID, report.EventCount), nil
}
