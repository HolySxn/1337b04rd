package httpServer

import (
	"imgBoard/internal/adapter/handler/http/middleware"
	"imgBoard/internal/port"
	"log/slog"
	"net/http"
)

func NewServer(
	logger *slog.Logger,
	sessionSrv port.SessionService,
) http.Handler {
	mux := http.NewServeMux()
	addRoutes(mux)

	var handler http.Handler = mux
	sessionHandler := middleware.SessionHandler(logger, sessionSrv)
	handler = sessionHandler(handler)

	return handler
}
