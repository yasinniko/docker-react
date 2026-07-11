package main

import (
	"log"
	"net/http"
	"os"

	"github.com/bank/cms/services/allocation-service/internal/handler"
)

func main() {
	addr := os.Getenv("HTTP_ADDR")
	if addr == "" {
		addr = ":8083"
	}
	h := handler.NewHandler()
	mux := http.NewServeMux()
	h.RegisterRoutes(mux)
	log.Printf("allocation-service listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}
