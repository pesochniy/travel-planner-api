package sqlite

import (
	"database/sql"
	"travel-planner-api/internal/storage"
)

type SQLiteTokenStore struct {
	db *sql.DB
}

func NewSQLiteTokenStore(db *sql.DB) *SQLiteTokenStore {
	return &SQLiteTokenStore{
		db: db,
	}
}

func (s *SQLiteTokenStore) Save(token, userID string) error {
	const query = `
		INSERT INTO tokens (token, user_id)
		VALUES (?, ?)
	`
	_, err := s.db.Exec(query, token, userID)
	return err
}

func (s *SQLiteTokenStore) GetUserID(token string) (string, error) {
	const query = `
		SELECT user_id FROM tokens
		WHERE token = ?
	`

	var userID string
	err := s.db.QueryRow(query, token).Scan(&userID)

	if err == sql.ErrNoRows {
		return "", storage.ErrTokenNotFound
	}
	if err != nil {
		return "", err
	}

	return userID, nil
}

func (s *SQLiteTokenStore) Delete(token string) error {
	_, err := s.db.Exec(
		`DELETE FROM tokens WHERE token = ?`,
		token,
	)
	return err
}
