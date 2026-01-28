package handler

import (
	"encoding/json"
	"net/http"
	"travel-planner-api/internal/domain"
	"travel-planner-api/internal/middleware"
	"travel-planner-api/internal/storage"

	"github.com/google/uuid"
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

type TripHandler struct {
	store storage.TripStore
}

func NewTripHandler(store storage.TripStore) *TripHandler {
	return &TripHandler{
		store: store,
	}
}

func (h *TripHandler) CreateTrip(w http.ResponseWriter, r *http.Request) {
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
		ID:        uuid.NewString(),
		Country:   req.Country,
		StartDate: req.StartDate,
		EndDate:   req.EndDate,
		UserID:    userID,
	}

	h.store.Create(trip)
	w.WriteHeader(http.StatusCreated)
}

func (h *TripHandler) GetTrips(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	trips, err := h.store.ListByUser(userID)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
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

func (h *TripHandler) DeleteTrip(w http.ResponseWriter, r *http.Request) {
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

	err := h.store.Delete(userID, id)
	if err != nil {
		w.WriteHeader(http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusNoContent)

}

func (h *TripHandler) UpdateTrip(w http.ResponseWriter, r *http.Request) {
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
	trip := domain.Trip{
		ID:        id,
		Country:   req.Country,
		StartDate: req.StartDate,
		EndDate:   req.EndDate,
		UserID:    userID,
	}
	err = h.store.Update(trip)
	if err != nil {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	w.WriteHeader(http.StatusOK)
}
