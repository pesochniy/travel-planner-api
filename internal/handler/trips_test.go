package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"travel-planner-api/internal/domain"
	"travel-planner-api/internal/middleware"
	"travel-planner-api/internal/service"
	"travel-planner-api/internal/storage"

	"golang.org/x/crypto/bcrypt"
)

func TestCreateTrip_Success(t *testing.T) {
	userStore := storage.NewInMemoryUserStore()
	tokenStore := storage.NewInMemoryTokenStore()
	tripStore := storage.NewInMemoryTripStore()
	tripService := service.NewTripService(tripStore)
	tripHandler := NewTripHandler(tripService)
	authMW := middleware.Auth(tokenStore)

	hash, _ := bcrypt.GenerateFromPassword([]byte("314"), bcrypt.DefaultCost)

	user := domain.User{
		ID:           "user-1",
		Username:     "pasha",
		PasswordHash: hash,
	}
	if err := userStore.Create(user); err != nil {
		t.Fatalf("failed to create user: %v", err)
	}
	token := "valid-token"
	if err := tokenStore.Save(token, user.ID); err != nil {
		t.Fatalf("failed to save token: %v", err)
	}

	body := CreateTripRequest{
		Country:   "Italy",
		StartDate: "2026-01-01",
		EndDate:   "2026-01-01",
	}
	data, _ := json.Marshal(body)

	req := httptest.NewRequest(
		http.MethodPost,
		"/trips",
		bytes.NewReader(data),
	)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)

	rr := httptest.NewRecorder()

	authMW(http.HandlerFunc(tripHandler.CreateTrip)).ServeHTTP(rr, req)

	if rr.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d", rr.Code)
	}

	trips, err := tripStore.ListByUser(user.ID)
	if err != nil {
		t.Fatalf("failed to list trips: %v", err)
	}

	if len(trips) != 1 {
		t.Fatalf("expected 1 trip, got %d", len(trips))
	}
}

func TestGetTrips_Success(t *testing.T) {
	userStore := storage.NewInMemoryUserStore()
	tokenStore := storage.NewInMemoryTokenStore()
	tripStore := storage.NewInMemoryTripStore()
	tripService := service.NewTripService(tripStore)
	tripHandler := NewTripHandler(tripService)
	authMW := middleware.Auth(tokenStore)

	hash, _ := bcrypt.GenerateFromPassword([]byte("314"), bcrypt.DefaultCost)

	user := domain.User{
		ID:           "user-1",
		Username:     "pasha",
		PasswordHash: hash,
	}
	if err := userStore.Create(user); err != nil {
		t.Fatalf("failed to create user: %v", err)
	}
	token := "valid-token"
	if err := tokenStore.Save(token, user.ID); err != nil {
		t.Fatalf("failed to save token: %v", err)
	}

	_ = tripStore.Create(domain.Trip{
		ID:        "trip-1",
		Country:   "Thailand",
		StartDate: "2026-01-10",
		EndDate:   "2026-02-28",
		UserID:    user.ID,
	})
	_ = tripStore.Create(domain.Trip{
		ID:        "trip-2",
		Country:   "Vietnam",
		StartDate: "2026-02-28",
		EndDate:   "2026-04-31",
		UserID:    user.ID,
	})

	req := httptest.NewRequest(
		http.MethodGet,
		"/trips",
		nil,
	)
	req.Header.Set("Authorization", "Bearer "+token)

	rr := httptest.NewRecorder()

	authMW(http.HandlerFunc(tripHandler.GetTrips)).ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rr.Code)
	}

	var resp []TripResponse
	err := json.Unmarshal(rr.Body.Bytes(), &resp)
	if err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}
	if len(resp) != 2 {
		t.Fatalf("expected 2 trips, got %d", len(resp))
	}
	if resp[0].Country == "" {
		t.Fatalf("expected country, got empty")
	}
}

func TestUpdateTrip_Success(t *testing.T) {

	userStore := storage.NewInMemoryUserStore()
	tokenStore := storage.NewInMemoryTokenStore()
	tripStore := storage.NewInMemoryTripStore()
	tripService := service.NewTripService(tripStore)
	tripHandler := NewTripHandler(tripService)
	authMW := middleware.Auth(tokenStore)

	hash, _ := bcrypt.GenerateFromPassword([]byte("314"), bcrypt.DefaultCost)

	user := domain.User{
		ID:           "user-1",
		Username:     "pasha",
		PasswordHash: hash,
	}
	if err := userStore.Create(user); err != nil {
		t.Fatalf("failed to create user: %v", err)
	}
	token := "valid-token"
	if err := tokenStore.Save(token, user.ID); err != nil {
		t.Fatalf("failed to save token: %v", err)
	}

	_ = tripStore.Create(domain.Trip{
		ID:        "trip-1",
		Country:   "Thailand",
		StartDate: "2026-01-10",
		EndDate:   "2026-02-28",
		UserID:    user.ID,
	})

	body := UpdateTripRequest{
		Country:   "Vietnam",
		StartDate: "2026-02-28",
		EndDate:   "2026-04-01",
	}
	data, _ := json.Marshal(body)

	req := httptest.NewRequest(
		http.MethodPut,
		"/trips/trip-1",
		bytes.NewReader(data),
	)
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")

	rr := httptest.NewRecorder()

	mux := http.NewServeMux()
	mux.Handle(
		"PUT /trips/{id}",
		authMW(http.HandlerFunc(tripHandler.UpdateTrip)),
	)

	mux.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rr.Code)
	}

	trips, err := tripStore.ListByUser(user.ID)
	if err != nil {
		t.Fatalf("failed to list trips: %v", err)
	}

	if trips[0].Country != "Vietnam" {
		t.Fatalf("expected country to be updated, got %s", trips[0].Country)
	}
}

func TestDeleteTrip_Success(t *testing.T) {

	userStore := storage.NewInMemoryUserStore()
	tokenStore := storage.NewInMemoryTokenStore()
	tripStore := storage.NewInMemoryTripStore()
	tripService := service.NewTripService(tripStore)
	tripHandler := NewTripHandler(tripService)
	authMW := middleware.Auth(tokenStore)

	hash, _ := bcrypt.GenerateFromPassword([]byte("314"), bcrypt.DefaultCost)

	user := domain.User{
		ID:           "user-1",
		Username:     "pasha",
		PasswordHash: hash,
	}
	if err := userStore.Create(user); err != nil {
		t.Fatalf("failed to create user: %v", err)
	}
	token := "valid-token"
	if err := tokenStore.Save(token, user.ID); err != nil {
		t.Fatalf("failed to save token: %v", err)
	}

	_ = tripStore.Create(domain.Trip{
		ID:        "trip-1",
		Country:   "Thailand",
		StartDate: "2026-01-10",
		EndDate:   "2026-02-28",
		UserID:    user.ID,
	})

	req := httptest.NewRequest(
		http.MethodDelete,
		"/trips/trip-1",
		nil,
	)
	req.Header.Set("Authorization", "Bearer "+token)

	rr := httptest.NewRecorder()

	mux := http.NewServeMux()
	mux.Handle(
		"DELETE /trips/{id}",
		authMW(http.HandlerFunc(tripHandler.DeleteTrip)),
	)

	mux.ServeHTTP(rr, req)

	if rr.Code != http.StatusNoContent {
		t.Fatalf("expected 204, got %d", rr.Code)
	}

	trips, err := tripStore.ListByUser(user.ID)
	if err != nil {
		t.Fatalf("failed to list trips: %v", err)
	}

	if len(trips) != 0 {
		t.Fatalf("expected country to be updated, got %s", trips[0].Country)
	}
}
