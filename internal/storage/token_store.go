package storage

type TokenStore interface {
	Save(token string, userID string) error
	GetUserID(token string) (string, error)
	Delete(token string) error
}
