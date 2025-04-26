package httpServer

import (
	"imgBoard/internal/port"
	"log/slog"
	"net/http"
	"text/template"
)

type BoardHandler struct {
	logger         *slog.Logger
	SessionService port.SessionService
}

type Post struct {
	ID    int
	Title string
	Image string 
}

func NewBoardHandler(logger *slog.Logger, sessionService port.SessionService) *BoardHandler {
	return &BoardHandler{
		logger:         logger,
		SessionService: sessionService,
	}
}

func (b *BoardHandler) CatalogHandler(w http.ResponseWriter, r *http.Request) {
	user, err := b.SessionService.GetSession(r.Context(), r.Header.Get("sessionID"))
	if err != nil {
		b.logger.Error("Failed to get session", "error", err)
		http.Error(w, "Failed to get session", http.StatusInternalServerError)
		return
	}

	posts := []Post{
		{ID: 1, Title: "First Post", Image: "https://example.com/image1.jpg"},
		{ID: 2, Title: "Second Post", Image: "https://example.com/image2.jpg"},
	}

	tmpl, err := template.ParseFiles("web/templates/catalog.html")
	if err != nil {
		http.Error(w, "Error loading template", http.StatusInternalServerError)
		return
	}

	err = tmpl.Execute(w, posts)
	if err != nil {
		http.Error(w, "Error rendering template", http.StatusInternalServerError)
	}

	err = tmpl.Execute(w, user)
	if err != nil {
		http.Error(w, "Error rendering template", http.StatusInternalServerError)
	}
}
