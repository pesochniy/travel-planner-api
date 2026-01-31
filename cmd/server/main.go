package main

import (
	"log"
	"net/http"
	"travel-planner-api/internal/handler"
	"travel-planner-api/internal/middleware"
	"travel-planner-api/internal/service"
	"travel-planner-api/internal/storage/sqlite"
)

func main() {

	db, err := sqlite.Open(
		"./app.db",
		"./internal/storage/sqlite/schema.sql",
	)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	userStore := sqlite.NewSQLiteUserStore(db)
	tokenStore := sqlite.NewSQLiteTokenStore(db)

	tripStore := sqlite.NewSQLiteTripStore(db)
	tripService := service.NewTripService(tripStore)
	tripHandler := handler.NewTripHandler(tripService)

	authHandler := handler.NewAuthHandler(userStore, tokenStore)

	authMW := middleware.Auth(tokenStore)

	mux := http.NewServeMux()

	mux.Handle("POST /login", http.HandlerFunc(authHandler.Login))
	mux.Handle("POST /register", http.HandlerFunc(authHandler.Register))

	mux.Handle("POST /trips", authMW(http.HandlerFunc(tripHandler.CreateTrip)))
	mux.Handle("GET /trips", authMW(http.HandlerFunc(tripHandler.GetTrips)))
	mux.Handle("PUT /trips/{id}", authMW(http.HandlerFunc(tripHandler.UpdateTrip)))
	mux.Handle("DELETE /trips/{id}", authMW(http.HandlerFunc(tripHandler.DeleteTrip)))

	mux.Handle("GET /trips/stats", authMW(http.HandlerFunc(tripHandler.GetTripStats)))

	log.Println("server started on :8080 :)")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
