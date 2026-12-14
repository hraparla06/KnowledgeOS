package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"github.com/hraparla06/KnowledgeOS/services/gateway/internal/health"
)

func main() {
	address := os.Getenv("KNOWLEDGEOS_LISTEN_ADDR")
	if address == "" {
		address = "127.0.0.1:8080"
	}
	server := &http.Server{
		Addr:              address,
		Handler:           health.NewHandler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       30 * time.Second,
	}
	log.Fatal(server.ListenAndServe())
}
