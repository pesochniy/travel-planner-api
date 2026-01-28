package handler

import (
	"encoding/json"
	"net/http"
	"travel-planner-api/internal/domain"
	"travel-planner-api/internal/storage"

	"github.com/google/uuid"
)

type AuthHandler struct {
	users  storage.UserStore
	tokens storage.TokenStore
}

func NewAuthHandler(users storage.UserStore, tokens storage.TokenStore) *AuthHandler {
	return &AuthHandler{
		users:  users,
		tokens: tokens,
	}
}
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	if req.Username == "" || req.Password == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	user := domain.User{
		ID:       uuid.NewString(),
		Username: req.Username,
		Password: req.Password, // пока plaintext
	}

	if err := h.users.Create(user); err != nil {
		w.WriteHeader(http.StatusConflict)
		return
	}

	w.WriteHeader(http.StatusCreated)
}
