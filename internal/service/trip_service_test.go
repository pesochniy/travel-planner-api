package service

import (
	"errors"
	"testing"
	"travel-planner-api/internal/domain"
	"travel-planner-api/internal/storage"
)

func TestCreateTrip_Success(t *testing.T) {
	store := storage.NewInMemoryTripStore()
	service := NewTripService(store)

	userID := "user-1"

	trip := domain.Trip{
		ID:        "trip-1",
		Country:   "Italy",
		StartDate: "2026-03-01",
		EndDate:   "2026-03-10",
		UserID:    userID,
	}
	if err := service.CreateTrip(trip); err != nil {
		t.Fatalf("create trip: %v", err)
	}

	trips, err := service.GetTrips(userID)
	if err != nil {
		t.Fatalf("list trips: %v", err)
	}

	if len(trips) != 1 {
		t.Fatalf("expected 1 trip, got %d", len(trips))
	}

	got := trips[0]

	if got.ID != trip.ID {
		t.Fatalf("expected id %s, got %s", trip.ID, got.ID)
	}
	if got.Country != trip.Country {
		t.Fatalf("expected country %s, got %s", trip.Country, got.Country)
	}
	if got.UserID != userID {
		t.Fatalf("expected userID %s, got %s", userID, got.UserID)
	}
	if got.StartDate != trip.StartDate {
		t.Fatalf("expected start %s, got %s", trip.StartDate, got.StartDate)
	}
	if got.EndDate != trip.EndDate {
		t.Fatalf("expected end %s, got %s", trip.EndDate, got.EndDate)
	}

}

func TestCreateTrip_Overlap(t *testing.T) {
	store := storage.NewInMemoryTripStore()
	service := NewTripService(store)

	userID := "user-1"

	trip1 := domain.Trip{
		ID:        "trip-1",
		Country:   "Italy",
		StartDate: "2026-03-01",
		EndDate:   "2026-03-10",
		UserID:    userID,
	}

	trip2 := domain.Trip{
		ID:        "trip-2",
		Country:   "France",
		StartDate: "2026-03-01",
		EndDate:   "2026-03-10",
		UserID:    userID,
	}
	err := service.CreateTrip(trip1)
	if err != nil {
		t.Fatalf("create trip: %v", err)
	}

	err = service.CreateTrip(trip2)
	if !errors.Is(err, ErrTripOverlap) {
		t.Fatalf("expected error: trip dates overlap, got: %v", err)
	}

}
func TestCreateTrip_EndBeforeStart(t *testing.T) {
	store := storage.NewInMemoryTripStore()
	service := NewTripService(store)

	userID := "user-1"

	trip1 := domain.Trip{
		ID:        "trip-1",
		Country:   "Italy",
		StartDate: "2026-03-01",
		EndDate:   "2026-02-10",
		UserID:    userID,
	}

	err := service.CreateTrip(trip1)
	if !errors.Is(err, ErrEndBeforeStart) {
		t.Fatalf("expected error: end date before start date, got: %v", err)
	}
}

func TestCreateTrip_InvalidDate(t *testing.T) {
	store := storage.NewInMemoryTripStore()
	service := NewTripService(store)

	userID := "user-1"

	trip := domain.Trip{
		ID:        "trip-1",
		Country:   "Italy",
		StartDate: "2026-01-01",
		EndDate:   "2026-02-30",
		UserID:    userID,
	}

	err := service.CreateTrip(trip)
	if !errors.Is(err, ErrInvalidDate) {
		t.Fatalf("expected error: invalid date, got: %v", err)
	}
}

func TestTotalDays_Empty(t *testing.T) {
	store := storage.NewInMemoryTripStore()
	service := NewTripService(store)

	userID := "user-1"

	sum, err := service.TotalDays(userID)
	if err != nil {
		t.Fatalf("total days error: %v", err)
	}
	if sum != 0 {
		t.Fatalf("sum is not 0, sum: %v", sum)
	}
}

func TestTotalDays_MultipleTrips(t *testing.T) {
	store := storage.NewInMemoryTripStore()
	service := NewTripService(store)

	userID := "user-1"
	trip1 := domain.Trip{
		ID:        "trip-1",
		Country:   "Italy",
		StartDate: "2026-01-01",
		EndDate:   "2026-01-11",
		UserID:    userID,
	}
	trip2 := domain.Trip{
		ID:        "trip-2",
		Country:   "France",
		StartDate: "2026-02-01",
		EndDate:   "2026-02-11",
		UserID:    userID,
	}
	trip3 := domain.Trip{
		ID:        "trip-3",
		Country:   "Germany",
		StartDate: "2026-03-01",
		EndDate:   "2026-03-11",
		UserID:    userID,
	}
	err := service.CreateTrip(trip1)
	if err != nil {
		t.Fatalf("create trip1: %v", err)
	}
	err = service.CreateTrip(trip2)
	if err != nil {
		t.Fatalf("create trip2: %v", err)
	}
	err = service.CreateTrip(trip3)
	if err != nil {
		t.Fatalf("create trip3: %v", err)
	}

	sum, err := service.TotalDays(userID)
	if err != nil {
		t.Fatalf("total days error: %v", err)
	}

	if sum != 33 {
		t.Fatalf("incorrect sum, sum: %v", sum)
	}
}
