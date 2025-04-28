package port

import (
	"context"
	"imgBoard/internal/core/domain"
)

type PostRepo interface {
	GetAllUnarchivedPosts(ctx context.Context) ([]domain.Post, error)
	GetAllArchivedPosts(ctx context.Context) ([]domain.Post, error)

	GetPost(ctx context.Context, id string) (*domain.Post, error)

	AddPost(ctx context.Context, post domain.Post) (int, error)

	ArchivePost(ctx context.Context, id int) error
}

type PostService interface {
	AddPost(ctx context.Context, post domain.Post) (int, error)

	GetAllUnarchivedPosts(ctx context.Context) ([]domain.Post, error)
	GetAllArchivedPosts(ctx context.Context) ([]domain.Post, error)

	GetPost(ctx context.Context, id string) (*domain.Post, error)
}
