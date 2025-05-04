package pgAdapter

import (
	"context"
	"log/slog"
	"time"

	"imgBoard/internal/core/domain"
	"imgBoard/pkg/postgresql"

	"github.com/jackc/pgx/v5/pgxpool"
)

type PostPG struct {
	db     *pgxpool.Pool
	logger *slog.Logger
}

func NewPostPG(db *pgxpool.Pool, logger *slog.Logger) *PostPG {
	return &PostPG{
		db:     db,
		logger: logger,
	}
}

func (r *PostPG) GetAllUnarchivedPosts(ctx context.Context) ([]domain.Post, error) {
	r.logger.Debug("Getting all posts from database")

	query := "SELECT * FROM posts WHERE archived = false ORDER BY created_at DESC"

	posts, err := postgresql.GetMany[domain.Post](ctx, r.db, query)
	if err != nil {
		return nil, err
	}
	return posts, nil
}

func (r *PostPG) GetAllArchivedPosts(ctx context.Context) ([]domain.Post, error) {
	r.logger.Debug("Getting all archived posts from database")

	query := "SELECT * FROM posts WHERE archived = true"

	posts, err := postgresql.GetMany[domain.Post](ctx, r.db, query)
	if err != nil {
		return nil, err
	}
	return posts, nil
}

func (r *PostPG) GetPost(ctx context.Context, id string) (*domain.Post, error) {
	r.logger.Debug("Getting post from database", "post_id", id)

	query := "SELECT * FROM posts WHERE id = $1"

	post, err := postgresql.GetOne[domain.Post](ctx, r.db, query, id)
	if err != nil {
		return nil, err
	}

	return post, nil
}

func (r *PostPG) AddPost(ctx context.Context, post domain.Post) (string, error) {
	r.logger.Debug("Creating post in database",
		"title", post.Title)

	query := "INSERT INTO posts (title, content, file_url, session_id) VALUES ($1, $2, $3, $4) RETURNING id"

	var id string
	err := r.db.QueryRow(ctx, query, post.Title, post.Content, post.FileURL, ctx.Value("session_id").(string)).Scan(&id)
	if err != nil {
		return "", err
	}

	return id, nil
}

func (r *PostPG) ArchivePost(ctx context.Context, id string) error {
	r.logger.Debug("Archiving post in database", "post_id", id)

	query := "UPDATE posts SET archived = true WHERE id = $1"

	_, err := r.db.Exec(ctx, query, id)
	if err != nil {
		return err
	}

	return nil
}

func (r *PostPG) HasComments(ctx context.Context, postID string) (bool, error) {
	var count int
	err := r.db.QueryRow(ctx, `
		SELECT COUNT(*) FROM comments WHERE post_id = $1
	`, postID).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *PostPG) GetLastCommentTime(ctx context.Context, postID string) (time.Time, error) {
	var t time.Time
	err := r.db.QueryRow(ctx, `
		SELECT created_at FROM comments
		WHERE post_id = $1
		ORDER BY created_at DESC
		LIMIT 1
	`, postID).Scan(&t)
	return t, err
}
