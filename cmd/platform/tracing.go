package main

import (
 "bytes"
 "context"
 "crypto/rand"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "net/http"
 "os"
 "time"
)

// A bounded, best-effort OTLP/HTTP JSON exporter. No request headers,
// query strings, credentials, or user payloads are exported.
func withTracing(next http.Handler, endpoint string) http.Handler {
 if endpoint == "" { return next }
 queue := make(chan []byte, 128)
 client := &http.Client{Timeout: 2*time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
 go func() {
  for payload := range queue {
   ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
   req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
   if err == nil {
    req.Header.Set("Content-Type","application/json")
    resp, err := client.Do(req)
    if err == nil { resp.Body.Close() }
   }
   cancel()
  }
 }()
 return http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  if r.Method != http.MethodGet || r.URL.Path != "/api/info" {next.ServeHTTP(w,r);return}
  var traceID [16]byte
  var spanID [8]byte
  if _,err:=rand.Read(traceID[:]);err!=nil {next.ServeHTTP(w,r);return}
  if _,err:=rand.Read(spanID[:]);err!=nil {next.ServeHTTP(w,r);return}
  start:=time.Now()
  next.ServeHTTP(w,r)
  span:=map[string]any{
   "traceId":hex.EncodeToString(traceID[:]),"spanId":hex.EncodeToString(spanID[:]),
   "name":"GET /api/info","kind":2,
   "startTimeUnixNano":fmt.Sprint(start.UnixNano()),"endTimeUnixNano":fmt.Sprint(time.Now().UnixNano()),
  }
  service:=os.Getenv("OTEL_SERVICE_NAME");if service==""{service="delivery-platform"}
  payload,err:=json.Marshal(map[string]any{"resourceSpans":[]any{map[string]any{
   "resource":map[string]any{"attributes":[]any{map[string]any{"key":"service.name","value":map[string]string{"stringValue":service}}}},
   "scopeSpans":[]any{map[string]any{"scope":map[string]string{"name":"delivery-platform.otlp"},"spans":[]any{span}}},
  }}})
  if err==nil{select{case queue<-payload:default:}}
 })
}
