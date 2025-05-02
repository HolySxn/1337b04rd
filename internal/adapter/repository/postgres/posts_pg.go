package pgAdapter

import (
	"context"
	"imgBoard/internal/core/domain"
	"imgBoard/pkg/postgresql"
	"log/slog"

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
		r.logger.Error("Failed to get all posts", "error", err)
		return nil, err
	}

	r.logger.Info("Got all unarchived posts")
	return posts, nil
}

func (r *PostPG) GetAllArchivedPosts(ctx context.Context) ([]domain.Post, error) {
	r.logger.Debug("Getting all archived posts from database")

	query := "SELECT * FROM posts WHERE archived = true"

	posts, err := postgresql.GetMany[domain.Post](ctx, r.db, query)
	if err != nil {
		r.logger.Error("Failed to get all archived posts", "error", err)
		return nil, err
	}

	r.logger.Info("Got all archived posts")
	return posts, nil
}

func (r *PostPG) GetPost(ctx context.Context, id string) (*domain.Post, error) {
	r.logger.Debug("Getting post from database", "post_id", id)

	query := "SELECT * FROM posts WHERE id = $1"

	post, err := postgresql.GetOne[domain.Post](ctx, r.db, query, id)
	if err != nil {
		r.logger.Error("Failed to get post", "error", err)
		return nil, err
	}

	r.logger.Info("Got post", "post_id", id)
	return post, nil
}

func (r *PostPG) AddPost(ctx context.Context, post domain.Post) (string, error) {
	r.logger.Debug("Creating post in database",
		"title", post.Title)

	query := "INSERT INTO posts (title, content, file_url, session_id) VALUES ($1, $2, $3, $4) RETURNING id"

	var id string
	err := r.db.QueryRow(ctx, query, post.Title, post.Content, post.FileURL, ctx.Value("session_id").(string)).Scan(&id)
	if err != nil {
		r.logger.Error("Failed to create post", "error", err)
		return "", err
	}

	r.logger.Info("Created post", "post_id", id)
	return id, nil
}

func (r *PostPG) ArchivePost(ctx context.Context, id int) error {
	r.logger.Debug("Archiving post in database", "post_id", id)

	query := "UPDATE posts SET archived = true WHERE id = $1"

	_, err := r.db.Exec(ctx, query, id)
	if err != nil {
		r.logger.Error("Failed to archive post", "error", err)
		return err
	}

	r.logger.Info("Archived post", "post_id", id)
	return nil
}
