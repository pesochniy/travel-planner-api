package main

import (
	"log"
	"net/http"
	"travel-planner-api/internal/handler"
	"travel-planner-api/internal/middleware"
	"travel-planner-api/internal/storage"
)

func main() {

	userStore := storage.NewInMemoryUserStore()
	tokenStore := storage.NewInMemoryTokenStore()

	store := storage.NewInMemoryTripStore()
	tripHandler := handler.NewTripHandler(store)
	authHandler := handler.NewAuthHandler(userStore, tokenStore)

	authMW := middleware.Auth(tokenStore)

	mux := http.NewServeMux()

	mux.HandleFunc("/health", handler.Health)
	mux.HandleFunc("/echo", handler.Echo)
	mux.Handle("POST /login", http.HandlerFunc(authHandler.Login))
	mux.Handle("POST /register", http.HandlerFunc(authHandler.Register))

	//mux.Handle("GET /protected", middleware.Auth(http.HandlerFunc(handler.Protected)))

	mux.Handle("POST /trips", authMW(http.HandlerFunc(tripHandler.CreateTrip)))
	mux.Handle("GET /trips", authMW(http.HandlerFunc(tripHandler.GetTrips)))
	mux.Handle("PUT /trips/{id}", authMW(http.HandlerFunc(tripHandler.UpdateTrip)))
	mux.Handle("DELETE /trips/{id}", authMW(http.HandlerFunc(tripHandler.DeleteTrip)))

	log.Println("server started on :8080 :)")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
