package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	"travel-planner-api/internal/handler"
	"travel-planner-api/internal/middleware"
	"travel-planner-api/internal/service"
	"travel-planner-api/internal/storage/sqlite"
)

type Config struct {
	HTTPAddr   string
	SQLitePath string
}

func loadConfig() Config {
	httpAddr := os.Getenv("HTTP_ADDR")
	if httpAddr == "" {
		httpAddr = ":8080"
	}

	sqlitePath := os.Getenv("SQLITE_PATH")
	if sqlitePath == "" {
		sqlitePath = "./app.db"
	}

	return Config{
		HTTPAddr:   httpAddr,
		SQLitePath: sqlitePath,
	}
}

func main() {
	cfg := loadConfig()

	db, err := sqlite.Open(
		cfg.SQLitePath,
		"./internal/storage/sqlite/schema.sql",
	)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	if _, err := db.Exec(`
	PRAGMA journal_mode = WAL;
	PRAGMA busy_timeout = 5000;
	PRAGMA foreign_keys = ON;
`); err != nil {
		log.Fatal(err)
	}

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

	srv := &http.Server{
		Addr:    cfg.HTTPAddr,
		Handler: mux,
	}

	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	go func() {
		log.Println("server started on :8080 :)")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	<-ctx.Done() // wait for Ctrl+C or SIGTERM

	log.Println("shutting down server...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("graceful shutdown failed: %v", err)
	} else {
		log.Printf("graceful shutdown compleated! ;)")
	}
}
