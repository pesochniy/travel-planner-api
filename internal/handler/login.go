package handler

import (
	"encoding/json"
	"net/http"

	"github.com/google/uuid"
)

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
