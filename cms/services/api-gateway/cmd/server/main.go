package main

import (
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"strings"
)

// API Gateway — routes, RBAC middleware stub, rate limiting hook.
func main() {
	addr := os.Getenv("HTTP_ADDR")
	if addr == "" {
		addr = ":8080"
	}

	routes := map[string]string{
		"/api/v1/assets":       envOr("ASSET_SERVICE_URL", "http://localhost:8081"),
		"/api/v1/valuations":   envOr("VALUATION_SERVICE_URL", "http://localhost:8082"),
		"/api/v1/allocations":  envOr("ALLOCATION_SERVICE_URL", "http://localhost:8083"),
		"/api/v1/margin":       envOr("MARGIN_SERVICE_URL", "http://localhost:8084"),
		"/api/v1/agreements":   envOr("AGREEMENT_SERVICE_URL", "http://localhost:8085"),
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok","service":"api-gateway"}`))
	})

	for prefix, target := range routes {
		proxy := newReverseProxy(target)
		p := prefix
		mux.HandleFunc(p+"/", func(w http.ResponseWriter, r *http.Request) {
			// TODO: JWT validation, RBAC permission check, request ID injection
			if !strings.HasPrefix(r.URL.Path, p) {
				r.URL.Path = p + strings.TrimPrefix(r.URL.Path, p)
			}
			proxy.ServeHTTP(w, r)
		})
		mux.HandleFunc(p, func(w http.ResponseWriter, r *http.Request) {
			proxy.ServeHTTP(w, r)
		})
	}

	log.Printf("api-gateway listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}

func newReverseProxy(target string) *httputil.ReverseProxy {
	u, err := url.Parse(target)
	if err != nil {
		log.Fatal(err)
	}
	return httputil.NewSingleHostReverseProxy(u)
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
