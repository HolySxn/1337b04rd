package middleware

import (
	"context"
	"imgBoard/internal/core/domain"
	"imgBoard/internal/port"
	"log/slog"
	"net/http"
	"time"
)

const SessionCookieName = "AuthSession"


func SessionHandler(logger *slog.Logger, sessionSrv port.SessionService) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var session *domain.Session
			cookie, err := r.Cookie(SessionCookieName)
			if err == nil {
				logger.Debug("Checking for existing session",
					"path", r.URL.Path,
					"cookie_hash", cookie.Value)
				session, err = sessionSrv.GetSession(r.Context(), cookie.Value)
				if err != nil {
					logger.Debug("Session not found",
						"path", r.URL.Path,
						"cookie_hash", cookie.Value)
				}
			}

			if session == nil {
				logger.Debug("Creating new session",
					"path", r.URL.Path)
				session, err = sessionSrv.CreateSession(r.Context())
				if err != nil {
					logger.Error("Failed to create session", "error", err)
					http.Error(w, "Failed to create session", http.StatusInternalServerError)
					return
				}
				cookie = &http.Cookie{
					Name:     SessionCookieName,
					Value:    session.ID,
					Path:     "/",
					Expires:  time.Now().Add(24 * time.Hour),
					HttpOnly: true,
					Secure:   true,
					SameSite: http.SameSiteStrictMode,
				}
				http.SetCookie(w, cookie)
				logger.Debug("New session created",
					"path", r.URL.Path,
					"cookie_hash", cookie.Value)
			}

			ctx := context.WithValue(r.Context(), "ssession", session)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
