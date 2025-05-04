package middleware

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"imgBoard/internal/core/domain"
)

var (
	mockSecret = "0e985a83d841abf05712eaf3f2c837924eecdf9242969bf65987d6886d01ae8c"
	logger     = slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelError}))
)

type MockSessionService struct {
	GetSessionFunc    func(ctx context.Context, sessionID string) (*domain.Session, error)
	CreateSessionFunc func(ctx context.Context) (string, error)
	UpdateNameFunc    func(ctx context.Context, newName string) error
}

func (m *MockSessionService) GetSession(ctx context.Context, sessionID string) (*domain.Session, error) {
	return m.GetSessionFunc(ctx, sessionID)
}

func (m *MockSessionService) CreateSession(ctx context.Context) (string, error) {
	return m.CreateSessionFunc(ctx)
}

func (m *MockSessionService) UpdateName(ctx context.Context, newName string) error {
	return m.UpdateNameFunc(ctx, newName)
}

func GenerateSignedCookie(name, value, secret string) (*http.Cookie, error) {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(name))
	mac.Write([]byte(value))
	signature := mac.Sum(nil)

	signedValue := string(signature) + value
	encodedValue := base64.URLEncoding.EncodeToString([]byte(signedValue))

	return &http.Cookie{
		Name:  name,
		Value: encodedValue,
		Path:  "/",
	}, nil
}

func TestSessionMiddleware_ValidSession(t *testing.T) {
	mockService := &MockSessionService{
		GetSessionFunc: func(ctx context.Context, sessionID string) (*domain.Session, error) {
			return &domain.Session{}, nil
		},
		CreateSessionFunc: func(ctx context.Context) (string, error) {
			return "newSessionID", nil
		},
		UpdateNameFunc: func(ctx context.Context, newName string) error {
			return nil
		},
	}

	middleware := SessionHandler(logger, mockService, mockSecret)

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sessionID := r.Context().Value(SessionIDKey).(string)
		if sessionID == "validSessionID" {
			w.WriteHeader(http.StatusOK)
			w.Write([]byte("Valid session"))
		} else {
			w.WriteHeader(http.StatusUnauthorized)
		}
	})

	cookie, err := GenerateSignedCookie(SessionCookieName, "validSessionID", mockSecret)
	if err != nil {
		t.Fatalf("failed to generate signed cookie: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.AddCookie(cookie)
	rec := httptest.NewRecorder()

	middleware(handler).ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rec.Code)
	}
}

func TestSessionMiddleware_InvalidSession(t *testing.T) {
	mockService := &MockSessionService{
		GetSessionFunc: func(ctx context.Context, sessionID string) (*domain.Session, error) {
			return nil, errors.New("invalid session")
		},
		CreateSessionFunc: func(ctx context.Context) (string, error) {
			return "newSessionID", nil
		},
		UpdateNameFunc: func(ctx context.Context, newName string) error {
			return nil
		},
	}

	middleware := SessionHandler(logger, mockService, mockSecret)

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sessionID := r.Context().Value(SessionIDKey).(string)
		if sessionID == "newSessionID" {
			w.WriteHeader(http.StatusOK)
			w.Write([]byte("New session created"))
		} else {
			w.WriteHeader(http.StatusUnauthorized)
		}
	})

	cookie, err := GenerateSignedCookie(SessionCookieName, "invalidSessionID", mockSecret)
	if err != nil {
		t.Fatalf("failed to generate signed cookie: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.AddCookie(cookie)
	rec := httptest.NewRecorder()

	middleware(handler).ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rec.Code)
	}
}

func TestSessionMiddleware_NoSessionCookie(t *testing.T) {
	mockService := &MockSessionService{
		GetSessionFunc: func(ctx context.Context, sessionID string) (*domain.Session, error) {
			return nil, errors.New("no session")
		},
		CreateSessionFunc: func(ctx context.Context) (string, error) {
			return "newSessionID", nil
		},
		UpdateNameFunc: func(ctx context.Context, newName string) error {
			return nil
		},
	}

	middleware := SessionHandler(logger, mockService, mockSecret)

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sessionID := r.Context().Value(SessionIDKey).(string)
		if sessionID == "newSessionID" {
			w.WriteHeader(http.StatusOK)
			w.Write([]byte("New session created"))
		} else {
			w.WriteHeader(http.StatusUnauthorized)
		}
	})

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()

	middleware(handler).ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rec.Code)
	}
}
