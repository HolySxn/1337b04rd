package port

import (
	"context"
	"time"

	"imgBoard/internal/core/domain"
)

type PostRepo interface {
	GetAllUnarchivedPosts(ctx context.Context) ([]domain.Post, error)
	GetAllArchivedPosts(ctx context.Context) ([]domain.Post, error)

	GetPost(ctx context.Context, id string) (*domain.Post, error)

	AddPost(ctx context.Context, post domain.Post) (string, error)

	ArchivePost(ctx context.Context, id string) error
	HasComments(ctx context.Context, postID string) (bool, error)
	GetLastCommentTime(ctx context.Context, postID string) (time.Time, error)
}

type PostService interface {
	AddPost(ctx context.Context, title, content string, fileData []byte, fileType string) (string, error)

	GetAllUnarchivedPosts(ctx context.Context) ([]domain.Post, error)
	GetAllArchivedPosts(ctx context.Context) ([]domain.Post, error)

	GetPost(ctx context.Context, id string) (*domain.Post, error)
}
