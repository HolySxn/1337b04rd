package httpServer

import (
	"imgBoard/internal/adapter/handler/http/middleware"
	"imgBoard/internal/port"
	"log/slog"
	"net/http"
	"text/template"
)

type BoardHandler struct {
	logger         *slog.Logger
	SessionService port.SessionService
}

type ErrorPage struct {
	Code    int
	Message string
}

type Post struct {
	ID    int
	Title string
	Image string
}

type PageData struct {
	User  User
	Posts []Post
}

type User struct {
	Name      string
	AvatarURL string
}

func NewBoardHandler(logger *slog.Logger, sessionService port.SessionService) *BoardHandler {
	return &BoardHandler{
		logger:         logger,
		SessionService: sessionService,
	}
}

func (b *BoardHandler) CatalogHandler(w http.ResponseWriter, r *http.Request) {
	session, err := b.SessionService.GetSession(r.Context(), r.Context().Value(middleware.SessionIDKey).(string))
	if err != nil {
		b.logger.Error("Failed to get session", "error", err)
		parseError(w, ErrorPage{
			Code:    http.StatusInternalServerError,
			Message: "Failed to get user data",
		})
		return
	}

	posts := []Post{
		{ID: 1, Title: "First Post", Image: "https://example.com/image1.jpg"},
		{ID: 2, Title: "Second Post", Image: "https://example.com/image2.jpg"},
	}

	user := User{
		Name:      session.Name,
		AvatarURL: session.AvatarURL,
	}

	pageData := PageData{
		Posts: posts,
		User:  user,
	}

	tmpl, err := template.ParseFiles("web/templates/catalog.html")
	if err != nil {
		b.logger.Debug("Error loading template", "error", err)
		parseError(w, ErrorPage{
			Code:    http.StatusInternalServerError,
			Message: "Error loading template",
		})
		return
	}

	err = tmpl.Execute(w, pageData)
	if err != nil {
		b.logger.Debug("Error rendering template", "error", err)
		parseError(w, ErrorPage{
			Code:    http.StatusInternalServerError,
			Message: "Error rendering template",
		})
		return
	}
}

func parseError(w http.ResponseWriter, page ErrorPage) {
	tmpl, err := template.ParseFiles("web/templates/error.html")
	if err != nil {
		http.Error(w, "Error loading page", http.StatusInternalServerError)
		return
	}

	err = tmpl.Execute(w, page)
	if err != nil {
		http.Error(w, "Error rendering template", http.StatusInternalServerError)
		return
	}
}
