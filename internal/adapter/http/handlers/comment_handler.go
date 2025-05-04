package handlers

import (
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"path"

	"imgBoard/internal/core/domain"
)

func (h *BoardHandler) CreateComment(w http.ResponseWriter, r *http.Request) {
	err := r.ParseMultipartForm(10 << 20)
	if err != nil {
		h.logger.Error("Error parsing form", slog.Any("error", err))
		http.Error(w, "Error parsing form", http.StatusBadRequest)
		return
	}

	postID := r.FormValue("post_id")
	parentID := r.FormValue("parent_id")
	fmt.Println(parentID)
	content := r.FormValue("comment")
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
			return
		}

		fileType = path.Ext(fileHeader.Filename)
	}

	comment := domain.AddCommentRequest{
		PostID:   postID,
		ParentID: parentID,
		Content:  content,
		FileData: buf,
		FileType: fileType,
	}

	err = h.CommentService.AddComment(r.Context(), comment)
	if err != nil {
		h.logger.Error("Failed to add comment", slog.Any("error", err))
		http.Error(w, "Failed to add comment", http.StatusInternalServerError)
		return
	}

	referer := r.Header.Get("Referer")
	if referer == "" {
		referer = fmt.Sprintf("/posts/%s", postID)
	}
	http.Redirect(w, r, referer, http.StatusSeeOther)
}
