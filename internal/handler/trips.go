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

type UpdateTripRequest struct {
	Country   string `json:"country"`
	StartDate string `json:"start_date"`
	EndDate   string `json:"end_date"`
}

type TripResponse struct {
	ID        string `json:"id"`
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

func GetTrips(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	trips := storage.TripsByUser[userID]

	resp := make([]TripResponse, 0, len(trips))
	for _, t := range trips {
		resp = append(resp, TripResponse{
			ID:        t.ID,
			Country:   t.Country,
			StartDate: t.StartDate,
			EndDate:   t.EndDate,
		})
	}

	data, err := json.Marshal(resp)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(data)
}

func DeleteTrip(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	id := r.PathValue("id")
	if id == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	trips := storage.TripsByUser[userID]
	for i, t := range trips {
		if t.ID == id {
			trips = append(trips[:i], trips[i+1:]...)
			storage.TripsByUser[userID] = trips
			w.WriteHeader(http.StatusNoContent)
			return
		}
	}
	w.WriteHeader(http.StatusNotFound)

}
func UpdateTrip(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	userID, ok := middleware.UserIDFromContext(ctx)
	if !ok {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	id := r.PathValue("id")
	if id == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	var req UpdateTripRequest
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
	trips := storage.TripsByUser[userID]

	for i := range trips {
		if trips[i].ID == id {
			trips[i].Country = req.Country
			trips[i].StartDate = req.StartDate
			trips[i].EndDate = req.EndDate

			storage.TripsByUser[userID] = trips
			w.WriteHeader(http.StatusOK)
			return
		}
	}

	w.WriteHeader(http.StatusNotFound)
}
