package httpServer

import (
	"log/slog"
	"net/http"

	"imgBoard/internal/adapter/http/handlers"
	"imgBoard/internal/adapter/http/middleware"
)

func NewServer(
	logger *slog.Logger,
	secret string,
	boardHandler *handlers.BoardHandler,
) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("./web/static"))))
	addRoutes(mux, boardHandler)

	var handler http.Handler = mux
	sessionHandler := middleware.SessionHandler(logger, boardHandler.SessionService, secret)
	handler = sessionHandler(handler)

	return handler
}
