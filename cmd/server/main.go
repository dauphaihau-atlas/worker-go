package main

import (
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"atlas/worker-go/internal/laravel"
	"atlas/worker-go/internal/userimport"
)

func main() {
	addr := getenv("HTTP_ADDR", ":8080")
	chunkSize := getenvInt("IMPORT_CHUNK_SIZE", 500)

	client := laravel.NewClient(
		getenv("LARAVEL_INTERNAL_URL", "http://localhost"),
		os.Getenv("LARAVEL_INTERNAL_TOKEN"),
		&http.Client{Timeout: 5 * time.Minute},
	)

	service := userimport.NewService(
		chunkSize,
		client,
	)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("POST /user-imports", userimport.StartHandler(service))

	log.Printf("worker-go listening on %s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}

func getenv(key string, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func getenvInt(key string, fallback int) int {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(value)
	if err != nil || parsed < 1 {
		return fallback
	}
	return parsed
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := userimport.EncodeJSON(w, payload); err != nil {
		log.Printf("write json response failed: %v", err)
	}
}
