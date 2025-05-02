package handlers

import (
	"io"
	"log/slog"
	"net/http"
	"path"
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

	file, fileHeader, err := r.FormFile("file")
	if err != nil && err != http.ErrMissingFile {
		http.Error(w, "File upload failed", http.StatusBadRequest)
		return
	}
	if file != nil {
		defer file.Close()
	}

	var buf []byte
	var fileType string
	if fileHeader != nil {
		buf, err = io.ReadAll(file)
		if err != nil {
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		}

		fileType = path.Ext(fileHeader.Filename)
	}

	_, err = b.PostService.AddPost(r.Context(), title, content, buf, fileType)
	if err != nil {
		http.Error(w, "Failed add post", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/posts", http.StatusSeeOther)
}
