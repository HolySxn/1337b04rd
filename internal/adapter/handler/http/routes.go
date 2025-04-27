package httpServer

import "net/http"

func addRoutes(mux *http.ServeMux, boardHandler *BoardHandler) {
	mux.HandleFunc("GET /posts", boardHandler.PostsHandler)
	mux.HandleFunc("GET /posts/archive", boardHandler.ArchivedPostsHandler)
	mux.HandleFunc("GET /posts/create", boardHandler.CreatePostHandler)
	// mux.HandleFunc("GET /posts/{id}", nil)
	// mux.HandleFunc("POST /posts", nil)
	// mux.HandleFunc("POST /posts/{post_id}/comments", nil)
	// mux.HandleFunc("POST /posts/{post_id}/comments/{comment_id}", nil)
}
