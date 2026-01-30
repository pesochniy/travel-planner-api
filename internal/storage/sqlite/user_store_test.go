package sqlite

import (
	"database/sql"
	"errors"
	"os"
	"testing"
	"travel-planner-api/internal/domain"
	"travel-planner-api/internal/storage"

	_ "modernc.org/sqlite"
)

func openTestDB(t *testing.T) *sql.DB {
	t.Helper()

	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open db: %v", err)
	}

	schema, err := os.ReadFile("schema.sql")
	if err != nil {
		t.Fatalf("read schema: %v", err)
	}

	if _, err := db.Exec(string(schema)); err != nil {
		t.Fatalf("apply schema: %v", err)
	}

	return db
}

func TestSQLiteUserStore_CreateAndFind(t *testing.T) {
	db := openTestDB(t)
	defer db.Close()

	store := NewSQLiteUserStore(db)

	user := domain.User{
		ID:           "user-1",
		Username:     "pasha",
		PasswordHash: []byte("hash"),
	}

	if err := store.Create(user); err != nil {
		t.Fatalf("create user: %v", err)
	}

	got, err := store.FindByUsername("pasha")
	if err != nil {
		t.Fatalf("find user: %v", err)
	}

	if got.ID != user.ID {
		t.Fatalf("expected id %s, got %s", user.ID, got.ID)
	}
	if got.Username != user.Username {
		t.Fatalf("expected username %s, got %s", user.Username, got.Username)
	}
	if len(got.PasswordHash) == 0 {
		t.Fatalf("password hash is empty")
	}
}

func TestSQLiteUserStore_Create_DuplicateUsername(t *testing.T) {
	db := openTestDB(t)
	defer db.Close()

	store := NewSQLiteUserStore(db)

	user1 := domain.User{
		ID:           "user-1",
		Username:     "pasha",
		PasswordHash: []byte("hash1"),
	}

	user2 := domain.User{
		ID:           "user-2",
		Username:     "pasha",
		PasswordHash: []byte("hash2"),
	}

	if err := store.Create(user1); err != nil {
		t.Fatalf("create first user: %v", err)
	}

	err := store.Create(user2)
	if err == nil {
		t.Fatalf("expected error, got nil")
	}

	if !errors.Is(err, storage.ErrUserAlreadyExists) {
		t.Fatalf("expected ErrUserAlreadyExists, got %v", err)
	}
}

func TestSQLiteUserStore_Find_NotFound(t *testing.T) {
	db := openTestDB(t)
	defer db.Close()

	store := NewSQLiteUserStore(db)

	_, err := store.FindByUsername("unknown")

	if err == nil {
		t.Fatalf("expected error, got nil")
	}

	if !errors.Is(err, storage.ErrUserNotFound) {
		t.Fatalf("expected ErrUserNotFound, got %v", err)
	}
}
