package handler

import "travel-planner-api/internal/storage"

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
