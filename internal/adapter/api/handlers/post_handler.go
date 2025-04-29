package handlers

import (
	"log/slog"
	"net/http"
)

func (b *BoardHandler) CreatePost(w http.ResponseWriter, r *http.Request) {
	err := r.ParseMultipartForm(10 << 20)
	if err != nil {
		b.logger.Error("Error parsing form", slog.Any("error", err))
		http.Error(w, "Error parsing form", http.StatusBadRequest)
		return
	}

	title := r.FormValue("subject")
	if title == "" {
		http.Error(w, "Subject is required", http.StatusBadRequest)
		return
	}

	content := r.FormValue("comment")
	if content == "" {
		http.Error(w, "Comment is required", http.StatusBadRequest)
		return
	}

	file, _, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "File upload failed", http.StatusBadRequest)
		return
	}
	defer file.Close()

	buf := []byte{}
	_, err = file.Read(buf)
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}

	_, err = b.PostService.AddPost(r.Context(), title, content, buf)
	if err != nil {
		http.Error(w, "Failed add post", http.StatusInternalServerError)
		return
	}

	// add json response

}
