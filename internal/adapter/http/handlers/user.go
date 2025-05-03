package handlers

import (
	"log/slog"
	"net/http"
)

func (b *BoardHandler) ChangeNameHandler(w http.ResponseWriter, r *http.Request) {
	err := r.ParseForm()
	if err != nil {
		b.logger.Error("Failed to parse form", slog.Any("error", err))
		parseError(w, ErrorPage{
			Code:    http.StatusInternalServerError,
			Message: "Error occured while getting form data",
		})
		return
	}

	newName := r.FormValue("new_name")
	if newName == "" {
		parseError(w, ErrorPage{
			Code:    http.StatusBadRequest,
			Message: "New name is required",
		})
		return
	}

	err = b.SessionService.UpdateName(r.Context(), newName)
	if err != nil {
		parseError(w, ErrorPage{
			Code:    http.StatusInternalServerError,
			Message: "Failed to update name",
		})
		return
	}

	http.Redirect(w, r, "/posts", http.StatusSeeOther)
}
