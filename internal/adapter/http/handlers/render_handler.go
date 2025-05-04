package handlers

import (
	"log/slog"
	"net/http"
	"text/template"
	"time"

	"imgBoard/internal/adapter/http/middleware"
)

func timeformat(t time.Time, layout string) string {
	return t.Format(layout)
}

func derefString(ptr *string) string {
	if ptr == nil {
		return ""
	}
	return *ptr
}

var funcMap = template.FuncMap{
	"derefString": derefString,
	"timeformat":  timeformat,
}

func renderTemplate(w http.ResponseWriter, tmpl string, data interface{}) {
	t := template.New(tmpl).Funcs(funcMap)
	t, err := t.ParseFiles("web/templates/" + tmpl)
	if err != nil {
		slog.Error("Error parsing template", "error", err)
		parseError(w, ErrorPage{
			Code:    http.StatusInternalServerError,
			Message: "Error parsing template",
		})
		return
	}
	err = t.Execute(w, data)
	if err != nil {
		parseError(w, ErrorPage{
			Code:    http.StatusInternalServerError,
			Message: "Error executing template",
		})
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

	renderTemplate(w, "catalog.html", pageData)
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
	if post.Archived {
		b.logger.Error("Failed to get post", "error", err)
		parseError(w, ErrorPage{
			Code:    http.StatusBadRequest,
			Message: "Failed to get post",
		})
		return
	}

	postCreator, err := b.SessionService.GetSession(r.Context(), post.SessionID)
	if err != nil {
		b.logger.Error("Failed to get session", "error", err)
		parseError(w, ErrorPage{
			Code:    http.StatusInternalServerError,
			Message: "Failed to get post",
		})
		return
	}

	getPost := GetPostResponse{
		Post:      post,
		AvatarURL: postCreator.AvatarURL,
		UserName:  postCreator.Name,
	}

	comments, err := b.CommentService.GetAllComments(r.Context(), postID)
	if err != nil {
		b.logger.Error("Failed to get comments", "error", err)
		parseError(w, ErrorPage{
			Code:    http.StatusInternalServerError,
			Message: "Failed to get comments",
		})
		return
	}

	getCommets := make([]GetCommentResponse, 0, len(comments))

	for _, comm := range comments {
		s, err := b.SessionService.GetSession(r.Context(), comm.SessionID)
		if err != nil {
			b.logger.Error("Failed to get session", "error", err)
			parseError(w, ErrorPage{
				Code:    http.StatusInternalServerError,
				Message: "Failed to get comments",
			})
			return
		}
		getCommets = append(getCommets, GetCommentResponse{
			Comment:   comm,
			AvatarURL: s.AvatarURL,
			UserName:  s.Name,
		})
	}

	pageData := PostPageData{
		User:     session,
		Post:     getPost,
		Comments: getCommets,
	}

	renderTemplate(w, "post.html", pageData)
}

func (b *BoardHandler) ArchivePostHandler(w http.ResponseWriter, r *http.Request) {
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
	if !post.Archived {
		b.logger.Error("Failed to get post", "error", err)
		parseError(w, ErrorPage{
			Code:    http.StatusBadRequest,
			Message: "Failed to get post",
		})
		return
	}

	postCreator, err := b.SessionService.GetSession(r.Context(), post.SessionID)
	if err != nil {
		b.logger.Error("Failed to get session", "error", err)
		parseError(w, ErrorPage{
			Code:    http.StatusInternalServerError,
			Message: "Failed to get post",
		})
		return
	}

	getPost := GetPostResponse{
		Post:      post,
		AvatarURL: postCreator.AvatarURL,
		UserName:  postCreator.Name,
	}

	comments, err := b.CommentService.GetAllComments(r.Context(), postID)
	if err != nil {
		b.logger.Error("Failed to get comments", "error", err)
		parseError(w, ErrorPage{
			Code:    http.StatusInternalServerError,
			Message: "Failed to get comments",
		})
		return
	}

	getCommets := make([]GetCommentResponse, 0, len(comments))

	for _, comm := range comments {
		s, err := b.SessionService.GetSession(r.Context(), comm.SessionID)
		if err != nil {
			b.logger.Error("Failed to get session", "error", err)
			parseError(w, ErrorPage{
				Code:    http.StatusInternalServerError,
				Message: "Failed to get comments",
			})
			return
		}
		getCommets = append(getCommets, GetCommentResponse{
			Comment:   comm,
			AvatarURL: s.AvatarURL,
			UserName:  s.Name,
		})
	}

	pageData := PostPageData{
		User:     session,
		Post:     getPost,
		Comments: getCommets,
	}

	renderTemplate(w, "archive-post.html", pageData)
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

	renderTemplate(w, "archive.html", pageData)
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

	pageData := PageData{
		User: session,
	}

	renderTemplate(w, "create-post.html", pageData)
}

func (b *BoardHandler) UserSettingsHandler(w http.ResponseWriter, r *http.Request) {
	session, err := b.SessionService.GetSession(r.Context(), r.Context().Value(middleware.SessionIDKey).(string))
	if err != nil {
		b.logger.Error("Failed to get session", "error", err)
		parseError(w, ErrorPage{
			Code:    http.StatusInternalServerError,
			Message: "Failed to get user data",
		})
		return
	}

	pageData := PageData{
		User: session,
	}

	renderTemplate(w, "settings.html", pageData)
}
