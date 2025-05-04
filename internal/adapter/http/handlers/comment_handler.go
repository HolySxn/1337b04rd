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
		parseError(w, ErrorPage{
			Code:    http.StatusBadRequest,
			Message: "Error parsing form",
		})
		return
	}

	postID := r.FormValue("post_id")
	parentID := r.FormValue("parent_id")
	fmt.Println(parentID)
	content := r.FormValue("comment")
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
		parseError(w, ErrorPage{
			Code:    http.StatusInternalServerError,
			Message: "Failed to add comment",
		})
		return
	}

	referer := r.Header.Get("Referer")
	if referer == "" {
		referer = fmt.Sprintf("/posts/%s", postID)
	}
	http.Redirect(w, r, referer, http.StatusSeeOther)
}
