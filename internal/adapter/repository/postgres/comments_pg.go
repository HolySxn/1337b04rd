package pgAdapter

import (
	"context"
	"log/slog"

	"imgBoard/internal/core/domain"
	"imgBoard/pkg/postgresql"

	"github.com/jackc/pgx/v5/pgxpool"
)

type CommentPG struct {
	db     *pgxpool.Pool
	logger *slog.Logger
}

func NewCommentPG(db *pgxpool.Pool, logger *slog.Logger) *CommentPG {
	return &CommentPG{
		db:     db,
		logger: logger,
	}
}

func (r *CommentPG) GetAllComments(ctx context.Context, postID string) ([]domain.Comment, error) {
	r.logger.Debug("Getting all comments from database", "post_id", postID)

	query := "SELECT * FROM comments WHERE post_id = $1 ORDER BY created_at DESC"

	comments, err := postgresql.GetMany[domain.Comment](ctx, r.db, query, postID)
	if err != nil {
		return nil, err
	}

	return comments, nil
}

func (r *CommentPG) AddComment(ctx context.Context, comment domain.Comment) (string, error) {
	r.logger.Debug("Adding comment to database", "comment", comment)

	query := "INSERT INTO comments (parent_id, post_id, session_id, file_url, content) VALUES ($1, $2, $3, $4, $5) RETURNING id"

	var id string
	err := r.db.QueryRow(ctx, query, comment.ParentID, comment.PostID, comment.SessionID, comment.FileURL, comment.Content).Scan(&id)
	if err != nil {
		return "", err
	}

	return id, nil
}
