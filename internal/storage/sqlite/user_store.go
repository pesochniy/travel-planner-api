package sqlite

import (
	"database/sql"
	"strings"
	"travel-planner-api/internal/domain"
	"travel-planner-api/internal/storage"
)

type SQLiteUserStore struct {
	db *sql.DB
}

func NewSQLiteUserStore(db *sql.DB) *SQLiteUserStore {
	return &SQLiteUserStore{
		db: db,
	}
}

func (s *SQLiteUserStore) Create(user domain.User) error {
	const query = `
		INSERT INTO users (id, username, password_hash)
		VALUES (?, ?, ?)
	`

	_, err := s.db.Exec(query, user.ID, user.Username, user.PasswordHash)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			return storage.ErrUserAlreadyExists
		}
		return err
	}

	return nil
}

func (s *SQLiteUserStore) FindByUsername(username string) (*domain.User, error) {
	const query = `
		SELECT id, username, password_hash
		FROM users
		WHERE username = ?
	`

	var u domain.User

	err := s.db.QueryRow(query, username).Scan(
		&u.ID,
		&u.Username,
		&u.PasswordHash,
	)

	if err == sql.ErrNoRows {
		return nil, storage.ErrUserNotFound
	}
	if err != nil {
		return nil, err
	}

	return &u, nil
}
