package main

import (
 "context"
 "embed"
 "fmt"
 "io/fs"
 "log/slog"
 "net/http"
 "os"
 "os/signal"
 "sync/atomic"
 "syscall"
 "time"
)

//go:embed web/*
var assets embed.FS
var version = "dev"

type application struct {
 ready atomic.Bool
 requests atomic.Uint64
 inflight atomic.Int64
 elapsed atomic.Uint64
 buckets [7]atomic.Uint64
}

var limits = [7]uint64{5,10,25,50,100,250,1000}

func (a *application) handler() http.Handler {
 mux := http.NewServeMux()
 web, _ := fs.Sub(assets, "web")
 mux.Handle("GET /", http.FileServer(http.FS(web)))
 mux.HandleFunc("GET /healthz", func(w http.ResponseWriter,r *http.Request){fmt.Fprintln(w,"ok")})
 mux.HandleFunc("GET /readyz", func(w http.ResponseWriter,r *http.Request){
  if !a.ready.Load(){http.Error(w,"not ready",503);return}
  fmt.Fprintln(w,"ready")
 })
 mux.HandleFunc("GET /api/info",func(w http.ResponseWriter,r *http.Request){
  w.Header().Set("Content-Type","application/json")
  fmt.Fprintf(w,"{\"service\":\"delivery-platform\",\"version\":%q}\n",version)
 })
 mux.HandleFunc("GET /metrics",func(w http.ResponseWriter,r *http.Request){
  w.Header().Set("Content-Type","text/plain; version=0.0.4")
  fmt.Fprintf(w,"# TYPE platform_http_requests_total counter\nplatform_http_requests_total %d\n",a.requests.Load())
  fmt.Fprintf(w,"# TYPE platform_http_inflight gauge\nplatform_http_inflight %d\n",a.inflight.Load())
  fmt.Fprintln(w,"# TYPE platform_http_duration_seconds histogram")
  for i,b:=range limits{fmt.Fprintf(w,"platform_http_duration_seconds_bucket{le=\"%.3f\"} %d\n",float64(b)/1000,a.buckets[i].Load())}
  n:=a.requests.Load()
  fmt.Fprintf(w,"platform_http_duration_seconds_bucket{le=\"+Inf\"} %d\nplatform_http_duration_seconds_count %d\nplatform_http_duration_seconds_sum %.9f\n",n,n,float64(a.elapsed.Load())/1e9)
 })
 return http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  w.Header().Set("X-Content-Type-Options","nosniff")
  w.Header().Set("X-Frame-Options","DENY")
  w.Header().Set("Content-Security-Policy","default-src 'self'; frame-ancestors 'none'; base-uri 'none'")
  if r.URL.Path=="/metrics" || r.URL.Path=="/healthz" || r.URL.Path=="/readyz" {mux.ServeHTTP(w,r);return}
  start:=time.Now();a.inflight.Add(1)
  defer func(){d:=time.Since(start);a.elapsed.Add(uint64(d.Nanoseconds()));for i,b:=range limits{if d<=time.Duration(b)*time.Millisecond{a.buckets[i].Add(1)}};a.requests.Add(1);a.inflight.Add(-1)}()
  mux.ServeHTTP(w,r)
 })
}

func main(){
 logger:=slog.New(slog.NewJSONHandler(os.Stdout,nil))
 a:=&application{}
 server:=&http.Server{Addr:":8080",Handler:withTracing(a.handler(),os.Getenv("OTEL_EXPORTER_OTLP_TRACES_ENDPOINT")),ReadHeaderTimeout:5*time.Second,ReadTimeout:10*time.Second,WriteTimeout:15*time.Second,IdleTimeout:60*time.Second,MaxHeaderBytes:1<<20}
 ctx,stop:=signal.NotifyContext(context.Background(),os.Interrupt,syscall.SIGTERM);defer stop()
 errCh:=make(chan error,1)
 a.ready.Store(true)
 go func(){logger.Info("listening","address",server.Addr,"version",version);errCh<-server.ListenAndServe()}()
 select{
 case err:=<-errCh:logger.Error("server stopped","error",err);os.Exit(1)
 case <-ctx.Done():
  a.ready.Store(false)
  shutdown,cancel:=context.WithTimeout(context.Background(),10*time.Second);defer cancel()
  if err:=server.Shutdown(shutdown);err!=nil{logger.Error("shutdown failed","error",err);os.Exit(1)}
 }
}
