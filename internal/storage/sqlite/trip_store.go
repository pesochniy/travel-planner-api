package sqlite

import (
	"database/sql"
	"errors"
	"travel-planner-api/internal/domain"
)

type SQLiteTripStore struct {
	db *sql.DB
}

func NewSQLiteTripStore(db *sql.DB) *SQLiteTripStore {
	return &SQLiteTripStore{
		db: db,
	}
}

func (s *SQLiteTripStore) Create(trip domain.Trip) error {
	const query = `
		INSERT INTO trips (id, country, start_date, end_date, user_id)
		VALUES (?, ?, ?, ?, ?)
	`

	_, err := s.db.Exec(
		query,
		trip.ID,
		trip.Country,
		trip.StartDate,
		trip.EndDate,
		trip.UserID,
	)

	return err
}

func (s *SQLiteTripStore) ListByUser(userID string) ([]domain.Trip, error) {
	const query = `
		SELECT id, country, start_date, end_date, user_id
		FROM trips
		WHERE user_id = ?
	`

	rows, err := s.db.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	trips := make([]domain.Trip, 0)

	for rows.Next() {
		var t domain.Trip
		err := rows.Scan(
			&t.ID,
			&t.Country,
			&t.StartDate,
			&t.EndDate,
			&t.UserID,
		)
		if err != nil {
			return nil, err
		}
		trips = append(trips, t)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return trips, nil
}

func (s *SQLiteTripStore) Delete(userID, tripID string) error {
	const query = `
		DELETE FROM trips
		WHERE id = ? AND user_id = ?
	`
	res, err := s.db.Exec(query, tripID, userID)
	if err != nil {
		return err
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}

	if affected == 0 {
		return errors.New("trip not found")
	}

	return nil
}

func (s *SQLiteTripStore) Update(trip domain.Trip) error {
	const query = `
		UPDATE trips
		SET country = ?, start_date = ?, end_date = ?
		WHERE id = ? AND user_id = ?
	`

	res, err := s.db.Exec(
		query,
		trip.Country,
		trip.StartDate,
		trip.EndDate,
		trip.ID,
		trip.UserID,
	)
	if err != nil {
		return err
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}

	if affected == 0 {
		return errors.New("trip not found")
	}

	return nil
}
