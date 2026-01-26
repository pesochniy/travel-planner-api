package handler

import (
	"encoding/json"
	"net/http"
	"travel-planner-api/internal/domain"
	"travel-planner-api/internal/middleware"
	"travel-planner-api/internal/storage"
)

type CreateTripRequest struct {
	Country   string `json:"country"`
	StartDate string `json:"start_date"`
	EndDate   string `json:"end_date"`
}

func CreateTrip(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	userID, ok := middleware.UserIDFromContext(ctx)
	if !ok {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	var req CreateTripRequest
	decoder := json.NewDecoder(r.Body)
	err := decoder.Decode(&req)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	if req.Country == "" ||
		req.StartDate == "" ||
		req.EndDate == "" {

		w.WriteHeader(http.StatusBadRequest)
		return
	}

	trip := domain.Trip{
		ID:        "trip_1",
		Country:   req.Country,
		StartDate: req.StartDate,
		EndDate:   req.EndDate,
		UserID:    userID,
	}

	storage.TripsByUser[userID] = append(
		storage.TripsByUser[userID],
		trip,
	)

	w.WriteHeader(http.StatusCreated)
}
