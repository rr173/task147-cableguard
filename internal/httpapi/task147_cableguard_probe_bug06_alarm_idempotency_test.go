package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"task147-cableguard/internal/clock"
	"task147-cableguard/internal/service"
	"task147-cableguard/internal/store"
	"testing"
)

func TestBug06_RepeatedAlarmReturnsExistingResult(t *testing.T) {
	ctx:=context.Background();st,err:=store.Open(filepath.Join(t.TempDir(),"bug06.db"));if err!=nil{t.Fatal(err)};defer st.Close();svc:=service.New(st,clock.Real{});station,err:=svc.CreateStation(ctx,service.CreateStationInput{Code:"AA",Name:"Alpha",Region:"north"});if err!=nil{t.Fatal(err)};api:=New(svc)
	body:=[]byte(`{"Source":"otdr","ExternalID":"same","TargetType":"station","TargetID":"`+station.ID+`","Severity":"warning","Message":"warm"}`)
	first:=httptest.NewRecorder();api.ServeHTTP(first,httptest.NewRequest(http.MethodPost,"/alarms",bytes.NewReader(body)));if first.Code!=http.StatusCreated{t.Fatalf("first=%d",first.Code)}
	second:=httptest.NewRecorder();api.ServeHTTP(second,httptest.NewRequest(http.MethodPost,"/alarms",bytes.NewReader(body)));if second.Code!=http.StatusOK{t.Fatalf("duplicate status=%d body=%s",second.Code,second.Body.String())};var got struct{Created bool `json:"created"`};if err=json.NewDecoder(second.Body).Decode(&got);err!=nil{t.Fatal(err)};if got.Created{t.Fatal("duplicate alarm was reported as newly created")}
}
