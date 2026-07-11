package main

import (
	"log"
	"net/http"
	"os"

	"github.com/bank/cms/services/agreement-service/internal/handler"
)

func main() {
	addr := os.Getenv("HTTP_ADDR")
	if addr == "" {
		addr = ":8085"
	}
	h := handler.NewHandler()
	mux := http.NewServeMux()
	h.RegisterRoutes(mux)
	log.Printf("agreement-service listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}
