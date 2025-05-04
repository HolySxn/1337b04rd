package handlers

import (
	"log/slog"
	"net/http"
	"text/template"

	"imgBoard/internal/core/domain"
	"imgBoard/internal/port"
)

type BoardHandler struct {
	logger         *slog.Logger
	SessionService port.SessionService
	PostService    port.PostService
	CommentService port.CommentService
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
	User     *domain.Session
	Post     GetPostResponse
	Comments []GetCommentResponse
}

type GetCommentResponse struct {
	domain.Comment
	AvatarURL string
	UserName  string
}

type GetPostResponse struct {
	*domain.Post
	AvatarURL string
	UserName  string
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
	postService port.PostService,
	commentService port.CommentService,
) *BoardHandler {
	return &BoardHandler{
		logger:         logger,
		SessionService: sessionService,
		PostService:    postService,
		CommentService: commentService,
	}
}
