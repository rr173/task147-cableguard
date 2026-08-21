package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"task147-cableguard/internal/clock"
	"task147-cableguard/internal/model"
	"task147-cableguard/internal/service"
	"task147-cableguard/internal/store"
	"testing"
)

func TestBug05_RecoveryCountsExecutingPlan(t *testing.T) {
	ctx := context.Background(); st, err := store.Open(filepath.Join(t.TempDir(), "bug05.db")); if err != nil { t.Fatal(err) }; defer st.Close(); svc := service.New(st, clock.Real{})
	a, _ := svc.CreateStation(ctx, service.CreateStationInput{Code:"AA",Name:"Alpha",Region:"n"}); b, _ := svc.CreateStation(ctx, service.CreateStationInput{Code:"BB",Name:"Bravo",Region:"m"}); c, _ := svc.CreateStation(ctx, service.CreateStationInput{Code:"CC",Name:"Charlie",Region:"s"})
	if _, err = svc.CreateFeed(ctx, service.CreateFeedInput{StationID:a.ID,Code:"FA",Capacity:10}); err != nil { t.Fatal(err) }; if _, err = svc.CreateFeed(ctx, service.CreateFeedInput{StationID:c.ID,Code:"FC",Capacity:10}); err != nil { t.Fatal(err) }
	ab, _ := svc.CreateSegment(ctx, service.CreateSegmentInput{Code:"AB",FromID:a.ID,ToID:b.ID,LengthKM:1,Capacity:10}); bc, _ := svc.CreateSegment(ctx, service.CreateSegmentInput{Code:"BC",FromID:b.ID,ToID:c.ID,LengthKM:1,Capacity:10}); _, err = svc.CreateSegment(ctx, service.CreateSegmentInput{Code:"CA",FromID:c.ID,ToID:a.ID,LengthKM:1,Capacity:10}); if err != nil { t.Fatal(err) }
	if _, err = svc.CreateCircuit(ctx, service.CreateCircuitInput{Code:"AC",Name:"Protected",Protected:true,SegmentIDs:[]string{ab.ID,bc.ID}}); err != nil { t.Fatal(err) }
	alarm, _, err := svc.ReportAlarm(ctx, service.ReportAlarmInput{Source:"otdr",ExternalID:"recover",TargetType:string(model.TargetSegment),TargetID:bc.ID,Severity:string(model.SeverityCritical),Message:"cut"}); if err != nil { t.Fatal(err) }; plan, err := svc.GeneratePlan(ctx,alarm.ID); if err != nil { t.Fatal(err) }; if err=svc.ApprovePlan(ctx,plan.ID);err!=nil{t.Fatal(err)};if err=svc.StartPlan(ctx,plan.ID);err!=nil{t.Fatal(err)}
	rr:=httptest.NewRecorder();New(svc).ServeHTTP(rr,httptest.NewRequest(http.MethodPost,"/recovery",nil));if rr.Code!=http.StatusOK{t.Fatalf("status=%d",rr.Code)};var got service.RecoveryReport;if err=json.NewDecoder(rr.Body).Decode(&got);err!=nil{t.Fatal(err)};if got.OpenPlans!=1{t.Fatalf("executing plan disappeared from recovery: %+v",got)}
}
