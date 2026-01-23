package main

import (
	"log"
	"net/http"
	"travel-planner-api/internal/handler"
)

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("/health", handler.Health)
	log.Println("server started on :8080 :)")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
