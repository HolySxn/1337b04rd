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
		parseError(w, ErrorPage{
			Code:    http.StatusBadRequest,
			Message: "Error parsing form",
		})
		return
	}

	title := r.FormValue("subject")
	if title == "" {
		parseError(w, ErrorPage{
			Code:    http.StatusBadRequest,
			Message: "Subject is required",
		})
		return
	}

	content := r.FormValue("comment")
	if content == "" {
		parseError(w, ErrorPage{
			Code:    http.StatusBadRequest,
			Message: "Comment is required",
		})
		return
	}

	file, fileHeader, err := r.FormFile("file")
	if err != nil && err != http.ErrMissingFile {
		parseError(w, ErrorPage{
			Code:    http.StatusBadRequest,
			Message: "File upload failed",
		})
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
			parseError(w, ErrorPage{
				Code:    http.StatusInternalServerError,
				Message: "Internal Server Error",
			})
			return
		}

		fileType = path.Ext(fileHeader.Filename)
		if fileType != ".jpeg" && fileType != ".jpg" && fileType != ".gif" && fileType != ".png" {
			parseError(w, ErrorPage{
				Code:    http.StatusBadRequest,
				Message: "Unsupported file type",
			})
			return
		}
	}

	_, err = b.PostService.AddPost(r.Context(), title, content, buf, fileType)
	if err != nil {
		parseError(w, ErrorPage{
			Code:    http.StatusInternalServerError,
			Message: "Failed to add post",
		})
		return
	}

	http.Redirect(w, r, "/posts", http.StatusSeeOther)
}
