package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
)

const addr = ":5179"

func main() {
	r := chi.NewRouter()

	r.Get("/", func(w http.ResponseWriter, _ *http.Request) {
		hostname, err := os.Hostname()
		if err != nil {
			hostname = "unknown"
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"token":    os.Getenv("KPZ_CHARLIE"),
			"hostname": hostname,
			"plum":     false,
			"version":  2,
		})
	})

	log.Printf("listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, r))
}