package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/miguelrfernandes/datahow-feature-flags/handler"
	"github.com/miguelrfernandes/datahow-feature-flags/service"
	"github.com/miguelrfernandes/datahow-feature-flags/store"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	memStore := store.NewMemoryStore()
	flagService := service.NewFlagService(memStore)
	flagHandler := handler.NewFlagHandler(flagService)

	mux := http.NewServeMux()
	flagHandler.RegisterRoutes(mux)

	addr := fmt.Sprintf(":%s", port)
	log.Printf("Starting server on %s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
