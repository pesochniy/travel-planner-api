package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"travel-planner-api/internal/domain"
	"travel-planner-api/internal/storage"
)

func TestLogin_Success(t *testing.T) {
	userStore := storage.NewInMemoryUserStore()
	tokenStore := storage.NewInMemoryTokenStore()

	authHandler := NewAuthHandler(userStore, tokenStore)

	err := userStore.Create(domain.User{
		ID:       "user-1",
		Username: "pasha",
		Password: "123",
	})
	if err != nil {
		t.Fatalf("failed to create user: %v", err)
	}

	body := LoginRequest{
		Username: "pasha",
		Password: "123",
	}

	data, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("failed to marshal body: %v", err)
	}

	req := httptest.NewRequest(
		http.MethodPost,
		"/login",
		bytes.NewReader(data),
	)
	req.Header.Set("Content-Type", "application/json")

	rr := httptest.NewRecorder()

	authHandler.Login(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rr.Code)
	}

	var resp LoginResponse
	err = json.Unmarshal(rr.Body.Bytes(), &resp)
	if err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}

	if resp.Token == "" {
		t.Fatalf("expected token, got empty string")
	}
}

func TestLogin_WrongPassword(t *testing.T) {
	userStore := storage.NewInMemoryUserStore()
	tokenStore := storage.NewInMemoryTokenStore()

	authHandler := NewAuthHandler(userStore, tokenStore)

	err := userStore.Create(domain.User{
		ID:       "user-1",
		Username: "pasha",
		Password: "123",
	})
	if err != nil {
		t.Fatalf("failed to create user: %v", err)
	}

	body := LoginRequest{
		Username: "pasha",
		Password: "wwrong",
	}

	data, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("failed to marshal body: %v", err)
	}

	req := httptest.NewRequest(
		http.MethodPost,
		"/login",
		bytes.NewReader(data),
	)
	req.Header.Set("Content-Type", "application/json")

	rr := httptest.NewRecorder()

	authHandler.Login(rr, req)

	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("expected status 401, got %d", rr.Code)
	}
}

func TestLogin_UserNotFound(t *testing.T) {
	userStore := storage.NewInMemoryUserStore()
	tokenStore := storage.NewInMemoryTokenStore()

	authHandler := NewAuthHandler(userStore, tokenStore)

	err := userStore.Create(domain.User{
		ID:       "user-1",
		Username: "pasha",
		Password: "123",
	})
	if err != nil {
		t.Fatalf("failed to create user: %v", err)
	}

	body := LoginRequest{
		Username: "NE_pasha",
		Password: "123",
	}

	data, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("failed to marshal body: %v", err)
	}

	req := httptest.NewRequest(
		http.MethodPost,
		"/login",
		bytes.NewReader(data),
	)
	req.Header.Set("Content-Type", "application/json")

	rr := httptest.NewRecorder()

	authHandler.Login(rr, req)

	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("expected status 401, got %d", rr.Code)
	}
}
