package sqlite

import (
	"errors"
	"testing"
	"travel-planner-api/internal/storage"
)

func TestSQLiteTokenStore_SaveAndGet(t *testing.T) {
	db := openTestDB(t)
	defer db.Close()

	store := NewSQLiteTokenStore(db)

	token := "token-123"
	userID := "user-1"

	if err := store.Save(token, userID); err != nil {
		t.Fatalf("save token: %v", err)
	}

	gotUserID, err := store.GetUserID(token)
	if err != nil {
		t.Fatalf("get user id: %v", err)
	}

	if gotUserID != userID {
		t.Fatalf("expected userID %s, got %s", userID, gotUserID)
	}
}

func TestSQLiteTokenStore_Delete(t *testing.T) {
	db := openTestDB(t)
	defer db.Close()

	store := NewSQLiteTokenStore(db)

	token := "token-123"
	userID := "user-1"

	if err := store.Save(token, userID); err != nil {
		t.Fatalf("save token: %v", err)
	}

	if err := store.Delete(token); err != nil {
		t.Fatalf("delete token: %v", err)
	}

	_, err := store.GetUserID(token)
	if err == nil {
		t.Fatalf("expected error after delete, got nil")
	}

	if !errors.Is(err, storage.ErrTokenNotFound) {
		t.Fatalf("expected ErrTokenNotFound, got %v", err)
	}
}
