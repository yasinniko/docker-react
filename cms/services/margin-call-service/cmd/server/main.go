package main

import (
	"log"
	"net/http"
	"os"

	"github.com/bank/cms/services/margin-call-service/internal/handler"
)

func main() {
	addr := os.Getenv("HTTP_ADDR")
	if addr == "" {
		addr = ":8084"
	}

	// Wire dependencies via DI container in production
	h := handler.NewHandler(nil)

	mux := http.NewServeMux()
	h.RegisterRoutes(mux)

	log.Printf("margin-call-service listening on %s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}
