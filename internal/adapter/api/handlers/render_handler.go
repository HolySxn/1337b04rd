package handlers

import (
	"imgBoard/internal/adapter/api/middleware"
	"log/slog"
	"net/http"
	"text/template"
	"time"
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
		http.Error(w, "Error parsing template", http.StatusInternalServerError)
		return
	}
	err = t.Execute(w, data)
	if err != nil {
		http.Error(w, "Error executing template", http.StatusInternalServerError)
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

	tmpl, err := template.ParseFiles("web/templates/catalog.html")
	if err != nil {
		b.logger.Debug("Error loading template", "error", err)
		parseError(w, ErrorPage{
			Code:    http.StatusInternalServerError,
			Message: "Error loading template",
		})
		return
	}

	err = tmpl.Execute(w, pageData)
	if err != nil {
		b.logger.Debug("Error rendering template", "error", err)
		parseError(w, ErrorPage{
			Code:    http.StatusInternalServerError,
			Message: "Error rendering template",
		})
		return
	}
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
	// tmpl, err := template.ParseFiles("web/templates/post.html")
	// if err != nil {
	// 	b.logger.Debug("Error loading template", "error", err)
	// 	parseError(w, ErrorPage{
	// 		Code:    http.StatusInternalServerError,
	// 		Message: "Error loading template",
	// 	})
	// 	return
	// }

	// err = tmpl.Execute(w, pageData)
	// if err != nil {
	// 	b.logger.Debug("Error rendering template", "error", err)
	// 	parseError(w, ErrorPage{
	// 		Code:    http.StatusInternalServerError,
	// 		Message: "Error rendering template",
	// 	})
	// 	return
	// }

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

	tmpl, err := template.ParseFiles("web/templates/archive.html")
	if err != nil {
		b.logger.Debug("Error loading template", "error", err)
		parseError(w, ErrorPage{
			Code:    http.StatusInternalServerError,
			Message: "Error loading template",
		})
		return
	}

	err = tmpl.Execute(w, pageData)
	if err != nil {
		b.logger.Debug("Error rendering template", "error", err)
		parseError(w, ErrorPage{
			Code:    http.StatusInternalServerError,
			Message: "Error rendering template",
		})
		return
	}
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

	tmpl, err := template.ParseFiles("web/templates/create-post.html")
	if err != nil {
		b.logger.Debug("Error loading template", "error", err)
		parseError(w, ErrorPage{
			Code:    http.StatusInternalServerError,
			Message: "Error loading template",
		})
		return
	}

	pageData := PageData{
		User: session,
	}

	err = tmpl.Execute(w, pageData)
	if err != nil {
		b.logger.Debug("Error rendering template", "error", err)
		parseError(w, ErrorPage{
			Code:    http.StatusInternalServerError,
			Message: "Error rendering template",
		})
		return
	}
}
