package sqlite

import (
	"database/sql"
	"errors"
	"strings"
	"travel-planner-api/internal/domain"
)

type SQLiteUserStore struct {
	db *sql.DB
}

type SQLiteTokenStore struct {
	db *sql.DB
}

var ErrUserAlreadyExists = errors.New("user already exists")
var ErrUserNotFound = errors.New("user not found")

func NewSQLiteUserStore(db *sql.DB) *SQLiteUserStore {
	return &SQLiteUserStore{
		db: db,
	}
}

func NewSQLiteTokenStore(db *sql.DB) *SQLiteTokenStore {
	return &SQLiteTokenStore{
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
			return ErrUserAlreadyExists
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
		return nil, ErrUserNotFound
	}
	if err != nil {
		return nil, err
	}

	return &u, nil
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
		return "", errors.New("token not found")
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
