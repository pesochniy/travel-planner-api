package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"travel-planner-api/internal/storage"
)

func testHandler(t *testing.T) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		userID, ok := UserIDFromContext(r.Context())
		if !ok || userID == "" {
			t.Fatalf("userID not found in context")
		}
		w.WriteHeader(http.StatusOK)
	})
}

func TestAuthMiddleware_ValidToken(t *testing.T) {
	tokenStore := storage.NewInMemoryTokenStore()
	authMW := Auth(tokenStore)

	err := tokenStore.Save("valid-token", "user-123")
	if err != nil {
		t.Fatalf("failed to save token: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/trips", nil)
	req.Header.Set("Authorization", "Bearer valid-token")

	rr := httptest.NewRecorder()

	authMW(testHandler(t)).ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rr.Code)
	}
}

func TestAuthMiddleware_NoToken(t *testing.T) {
	tokenStore := storage.NewInMemoryTokenStore()
	authMW := Auth(tokenStore)

	req := httptest.NewRequest(http.MethodGet, "/trips", nil)
	rr := httptest.NewRecorder()

	authMW(testHandler(t)).ServeHTTP(rr, req)

	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rr.Code)
	}
}

func TestAuthMiddleware_InvalidToken(t *testing.T) {
	tokenStore := storage.NewInMemoryTokenStore()
	authMW := Auth(tokenStore)

	req := httptest.NewRequest(http.MethodGet, "/trips", nil)
	req.Header.Set("Authorization", "Bearer badtoken")

	rr := httptest.NewRecorder()

	authMW(testHandler(t)).ServeHTTP(rr, req)

	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rr.Code)
	}
}
