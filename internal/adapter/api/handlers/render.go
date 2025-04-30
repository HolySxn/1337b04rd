package handlers

import (
	"imgBoard/internal/adapter/api/middleware"
	"imgBoard/internal/core/domain"
	"imgBoard/internal/port"
	"log/slog"
	"net/http"
	"text/template"
)

type BoardHandler struct {
	logger         *slog.Logger
	SessionService port.SessionService
	PostService    port.PostService
}

type ErrorPage struct {
	Code    int
	Message string
}

type PageData struct {
	User  *domain.Session
	Posts []domain.Post
}

type PostPageData struct {
	User *domain.Session
	Post *domain.Post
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

func NewBoardHandler(
	logger *slog.Logger,
	sessionService port.SessionService,
	postService port.PostService) *BoardHandler {
	return &BoardHandler{
		logger:         logger,
		SessionService: sessionService,
		PostService:    postService,
	}
}

func (b *BoardHandler) UnarchivedPostsHandler(w http.ResponseWriter, r *http.Request) {
	session, err := b.SessionService.GetSession(r.Context(), r.Context().Value(middleware.SessionIDKey).(string))
	if err != nil {
		b.logger.Error("Failed to get session", "error", err)
		parseError(w, ErrorPage{
			Code:    http.StatusInternalServerError,
			Message: "Failed to get user data",
		})
		return
	}

	posts, err := b.PostService.GetAllUnarchivedPosts(r.Context())
	if err != nil {
		b.logger.Error("Failed to get posts", "error", err)
		parseError(w, ErrorPage{
			Code:    http.StatusInternalServerError,
			Message: "Failed to get posts",
		})
		return
	}

	b.logger.Debug("Got posts", "posts", posts)

	pageData := PageData{
		Posts: posts,
		User:  session,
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

func (b *BoardHandler) PostHandler(w http.ResponseWriter, r *http.Request) {
	session, err := b.SessionService.GetSession(r.Context(), r.Context().Value(middleware.SessionIDKey).(string))
	if err != nil {
		b.logger.Error("Failed to get session", "error", err)
		parseError(w, ErrorPage{
			Code:    http.StatusInternalServerError,
			Message: "Failed to get user data",
		})
		return
	}

	postID := r.PathValue("post_id")
	post, err := b.PostService.GetPost(r.Context(), postID)
	if err != nil {
		b.logger.Error("Failed to get post", "error", err)
		parseError(w, ErrorPage{
			Code:    http.StatusInternalServerError,
			Message: "Failed to get post",
		})
		return
	}

	pageData := PostPageData{
		User: session,
		Post: post,
	}

	tmpl, err := template.ParseFiles("web/templates/post.html")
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

func (b *BoardHandler) ArchivedPostsHandler(w http.ResponseWriter, r *http.Request) {
	session, err := b.SessionService.GetSession(r.Context(), r.Context().Value(middleware.SessionIDKey).(string))
	if err != nil {
		b.logger.Error("Failed to get session", "error", err)
		parseError(w, ErrorPage{
			Code:    http.StatusInternalServerError,
			Message: "Failed to get user data",
		})
		return
	}

	posts, err := b.PostService.GetAllArchivedPosts(r.Context())
	if err != nil {
		b.logger.Error("Failed to get posts", "error", err)
		parseError(w, ErrorPage{
			Code:    http.StatusInternalServerError,
			Message: "Failed to get posts",
		})
		return
	}

	pageData := PageData{
		User:  session,
		Posts: posts,
	}

	tmpl, err := template.ParseFiles("web/templates/archive.html")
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

func (b *BoardHandler) CreatePostHandler(w http.ResponseWriter, r *http.Request) {
	session, err := b.SessionService.GetSession(r.Context(), r.Context().Value(middleware.SessionIDKey).(string))
	if err != nil {
		b.logger.Error("Failed to get session", "error", err)
		parseError(w, ErrorPage{
			Code:    http.StatusInternalServerError,
			Message: "Failed to get user data",
		})
		return
	}

	tmpl, err := template.ParseFiles("web/templates/create-post.html")
	if err != nil {
		b.logger.Debug("Error loading template", "error", err)
		parseError(w, ErrorPage{
			Code:    http.StatusInternalServerError,
			Message: "Error loading template",
		})
		return
	}

	pageData := PageData{
		User: session,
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
