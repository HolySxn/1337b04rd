package httpServer

import (
	"net/http"

	"imgBoard/internal/adapter/http/handlers"
)

func addRoutes(mux *http.ServeMux, boardHandler *handlers.BoardHandler) {
	mux.HandleFunc("GET /posts", boardHandler.UnarchivedPostsHandler)
	mux.HandleFunc("GET /posts/archive", boardHandler.ArchivedPostsHandler)
	mux.HandleFunc("GET /posts/archive/{post_id}", boardHandler.ArchivePostHandler)
	mux.HandleFunc("GET /posts/create", boardHandler.CreatePostHandler)
	mux.HandleFunc("GET /posts/{post_id}", boardHandler.PostHandler)
	mux.HandleFunc("POST /posts", boardHandler.CreatePost)
	mux.HandleFunc("POST /posts/{post_id}/comments", boardHandler.CreateComment)
	mux.HandleFunc("POST /comments", boardHandler.CreateComment)
	mux.HandleFunc("GET /settings", boardHandler.UserSettingsHandler)
	mux.HandleFunc("POST /user/change-name", boardHandler.ChangeNameHandler)
}
