package main

import (
	"log"
	"net/http"
	"travel-planner-api/internal/handler"
	"travel-planner-api/internal/middleware"
	"travel-planner-api/internal/storage"
)

func main() {

	store := storage.NewInMemoryTripStore()
	tripHandler := handler.NewTripHandler(store)

	mux := http.NewServeMux()

	mux.HandleFunc("/health", handler.Health)
	mux.HandleFunc("/echo", handler.Echo)
	mux.HandleFunc("POST /login", handler.Login)
	mux.Handle("GET /protected", middleware.Auth(http.HandlerFunc(handler.Protected)))

	mux.Handle("POST /trips", middleware.Auth(http.HandlerFunc(tripHandler.CreateTrip)))
	mux.Handle("GET /trips", middleware.Auth(http.HandlerFunc(tripHandler.GetTrips)))
	mux.Handle("DELETE /trips/{id}", middleware.Auth(http.HandlerFunc(tripHandler.DeleteTrip)))
	mux.Handle("PUT /trips/{id}", middleware.Auth(http.HandlerFunc(tripHandler.UpdateTrip)))

	log.Println("server started on :8080 :)")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
