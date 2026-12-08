package main

import (
 "encoding/json"
 "net/http/httptest"
 "strings"
 "testing"
)

func TestEndpoints(t *testing.T){
 a:=&application{};h:=a.handler()
 check:=func(path string,want int) *httptest.ResponseRecorder{
  t.Helper();w:=httptest.NewRecorder();h.ServeHTTP(w,httptest.NewRequest("GET",path,nil))
  if w.Code!=want{t.Fatalf("%s: got %d want %d",path,w.Code,want)}
  return w
 }
 check("/readyz",503);a.ready.Store(true);check("/readyz",200);check("/healthz",200)
 w:=check("/api/info",200);var v map[string]string
 if err:=json.Unmarshal(w.Body.Bytes(),&v);err!=nil||v["service"]!="delivery-platform"{t.Fatal(w.Body.String())}
 if w.Header().Get("X-Content-Type-Options")!="nosniff"{t.Fatal("missing header")}
 check("/",200);check("/missing",404)
 if !strings.Contains(check("/metrics",200).Body.String(),"platform_http_requests_total 3"){t.Fatal("unexpected metric")}
}
func TestMethod(t *testing.T){
 a:=&application{};w:=httptest.NewRecorder();a.handler().ServeHTTP(w,httptest.NewRequest("POST","/api/info",nil))
 if w.Code!=405{t.Fatal(w.Code)}
}
