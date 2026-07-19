package main

import (
	"log"
	"net/http"

	"github.com/noranorab/sentinel-ai/backend/internal/api"
)

func main() {
	mux := api.NewRouter()

	addr := ":8081"
	log.Printf("sentinel-ai backend listening on %s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}
