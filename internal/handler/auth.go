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

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type RegisterRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type LoginResponse struct {
	Token string `json:"token"`
}

func NewAuthHandler(users storage.UserStore, tokens storage.TokenStore) *AuthHandler {
	return &AuthHandler{
		users:  users,
		tokens: tokens,
	}
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	if req.Username == "" || req.Password == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	user, err := h.users.FindByUsername(req.Username)
	if err != nil {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	if user.Password != req.Password {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	token := uuid.NewString()

	if err := h.tokens.Save(token, user.ID); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	resp := LoginResponse{Token: token}
	data, err := json.Marshal(resp)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(data)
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
