package main

import (
 "encoding/json"
 "net/http"
 "net/http/httptest"
 "testing"
 "time"
)

func TestTraceExport(t *testing.T) {
 got:=make(chan map[string]any,1)
 collector:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  var payload map[string]any
  if err:=json.NewDecoder(r.Body).Decode(&payload);err!=nil {http.Error(w,"bad payload",400);return}
  got<-payload
  w.WriteHeader(200)
 }))
 defer collector.Close()
 a:=&application{}
 h:=withTracing(a.handler(),collector.URL)
 w:=httptest.NewRecorder()
 h.ServeHTTP(w,httptest.NewRequest("GET","/api/info?secret=not-exported",nil))
 if w.Code!=200 {t.Fatal(w.Code)}
 select {
 case payload:=<-got:
  resources,ok:=payload["resourceSpans"].([]any);if !ok||len(resources)!=1{t.Fatalf("invalid trace payload: %v",payload)}
 case <-time.After(5*time.Second):t.Fatal("trace export timed out")
 }
}
