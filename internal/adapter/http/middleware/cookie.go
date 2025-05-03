package middleware

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"imgBoard/internal/port"
	"log/slog"
	"net/http"
	"time"
)

const (
	SessionCookieName = "AuthSession"
	SessionIDKey      = "session_id"
)

var (
	ErrValueTooLong = errors.New("cookie value too long")
	ErrInvalidValue = errors.New("invalid cookie value")
)

func SessionHandler(logger *slog.Logger, sessionSrv port.SessionService, secret string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var sessionID string

			sessionID, err := ReadSigned(r, secret)
			if err != nil {
				if err != ErrInvalidValue && err != http.ErrNoCookie {
					logger.Error("Failed to read session cookie", "err", err)
					http.Error(w, "Internal Server Error", http.StatusInternalServerError)
					return
				}
				logger.Debug("Invalid session cookie", "err", err)
			}
			

			if sessionID != "" {
				_, err := sessionSrv.GetSession(r.Context(), sessionID)
				if err != nil {
					logger.Warn("Invalid session", "session_id", sessionID, "err", err)
					sessionID = ""
				}
			}

			if sessionID == "" {
				sessionID, err = sessionSrv.CreateSession(r.Context())
				if err != nil {
					logger.Error("Failed to create session", "err", err)
					http.Error(w, "Internal Server Error", http.StatusInternalServerError)
					return
				}

				cookie := &http.Cookie{
					Name:     SessionCookieName,
					Value:    sessionID,
					Path:     "/",
					Expires:  time.Now().Add(24 * time.Hour * 7),
					Secure:   true,
					HttpOnly: true,
					SameSite: http.SameSiteLaxMode,
				}
				err = WriteSigned(w, cookie, secret)
				if err != nil {
					logger.Error("Failed to write session cookie", "err", err)
					http.Error(w, "Internal Server Error", http.StatusInternalServerError)
					return
				}

				logger.Debug("Created new session", "session_id", sessionID)
			}

			ctx := context.WithValue(r.Context(), SessionIDKey, sessionID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}


func Read(r *http.Request) (string, error) {
	cookie, err := r.Cookie(SessionCookieName)
	if err != nil {
		if err == http.ErrNoCookie {
			return "", http.ErrNoCookie
		}
		return "", err
	}

	value, err := base64.URLEncoding.DecodeString(cookie.Value)
	if err != nil {
		return "", ErrInvalidValue
	}

	return string(value), nil
}

func Write(w http.ResponseWriter, cookie *http.Cookie) error {
	cookie.Value = base64.URLEncoding.EncodeToString([]byte(cookie.Value))
	if len(cookie.String()) > 4096 {
		return ErrValueTooLong
	}

	http.SetCookie(w, cookie)
	return nil
}

func WriteSigned(w http.ResponseWriter, cookie *http.Cookie, secret string) error{
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(cookie.Name))
	mac.Write([]byte(cookie.Value))
	signature := mac.Sum(nil)

	cookie.Value = string(signature) + cookie.Value

	return Write(w, cookie)
}

func ReadSigned(r *http.Request, secret string) (string, error) {
	signedValue, err := Read(r)
	if err != nil {
		return "", err
	}

	if len(signedValue) < sha256.Size {
		return "", ErrInvalidValue
	}

	signature := signedValue[:sha256.Size]
	value := signedValue[sha256.Size:]

	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(SessionCookieName))
	mac.Write([]byte(value))
	expectedSignature := mac.Sum(nil)

	if !hmac.Equal([]byte(signature), expectedSignature) {
		return "", ErrInvalidValue
	}

	return value, nil
}