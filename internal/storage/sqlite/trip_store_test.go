package sqlite

import (
	"testing"

	"travel-planner-api/internal/domain"
)

func TestSQLiteTripStore_CreateAndList(t *testing.T) {
	db := openTestDB(t)
	defer db.Close()

	store := NewSQLiteTripStore(db)

	userID := "user-1"

	trip := domain.Trip{
		ID:        "trip-1",
		Country:   "Italy",
		StartDate: "2026-03-01",
		EndDate:   "2026-03-10",
		UserID:    userID,
	}

	if err := store.Create(trip); err != nil {
		t.Fatalf("create trip: %v", err)
	}

	trips, err := store.ListByUser(userID)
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
}

func TestSQLiteTripStore_ListEmpty(t *testing.T) {
	db := openTestDB(t)
	defer db.Close()

	store := NewSQLiteTripStore(db)

	trips, err := store.ListByUser("user-1")
	if err != nil {
		t.Fatalf("list trips: %v", err)
	}
	if trips == nil {
		t.Fatalf("expected empty slice, got nil")
	}
	if len(trips) != 0 {
		t.Fatalf("expected 0 trip, got %d", len(trips))
	}
}

func TestSQLiteTripStore_Update(t *testing.T) {
	db := openTestDB(t)
	defer db.Close()

	store := NewSQLiteTripStore(db)

	userID := "user-1"

	trip1 := domain.Trip{
		ID:        "trip-1",
		Country:   "Italy",
		StartDate: "2026-03-01",
		EndDate:   "2026-03-10",
		UserID:    userID,
	}

	trip2 := domain.Trip{
		ID:        "trip-1",
		Country:   "France",
		StartDate: "2025-03-01",
		EndDate:   "2025-03-10",
		UserID:    userID,
	}

	if err := store.Create(trip1); err != nil {
		t.Fatalf("create trip: %v", err)
	}

	if err := store.Update(trip2); err != nil {
		t.Fatalf("update trip: %v", err)
	}

	trips, err := store.ListByUser(userID)
	if err != nil {
		t.Fatalf("list trips: %v", err)
	}

	if len(trips) != 1 {
		t.Fatalf("expected 1 trip, got %d", len(trips))
	}

	got := trips[0]

	if got.Country != trip2.Country {
		t.Fatalf("expected country %s, got %s", trip2.Country, got.Country)
	}
	if got.StartDate != trip2.StartDate {
		t.Fatalf("expected userID %s, got %s", userID, got.UserID)
	}
	if got.EndDate != trip2.EndDate {
		t.Fatalf("expected userID %s, got %s", userID, got.UserID)
	}
}

func TestSQLiteTripStore_Delete(t *testing.T) {
	db := openTestDB(t)
	defer db.Close()

	store := NewSQLiteTripStore(db)

	userID := "user-1"

	trip := domain.Trip{
		ID:        "trip-1",
		Country:   "Italy",
		StartDate: "2026-03-01",
		EndDate:   "2026-03-10",
		UserID:    userID,
	}

	if err := store.Create(trip); err != nil {
		t.Fatalf("create trip: %v", err)
	}

	if err := store.Delete(userID, "trip-1"); err != nil {
		t.Fatalf("delete trip: %v", err)
	}

	trips, err := store.ListByUser(userID)
	if err != nil {
		t.Fatalf("list trips: %v", err)
	}

	if len(trips) != 0 {
		t.Fatalf("expected 0 trips, got %d", len(trips))
	}
}

func TestSQLiteTripStore_Delete_WrongUser(t *testing.T) {
	db := openTestDB(t)
	defer db.Close()

	store := NewSQLiteTripStore(db)

	trip := domain.Trip{
		ID:        "trip-1",
		Country:   "Italy",
		StartDate: "2026-03-01",
		EndDate:   "2026-03-10",
		UserID:    "user-1",
	}

	if err := store.Create(trip); err != nil {
		t.Fatalf("create trip: %v", err)
	}

	err := store.Delete("user-2", "trip-1")
	if err == nil {
		t.Fatalf("expected error when deleting чужой trip")
	}
}
