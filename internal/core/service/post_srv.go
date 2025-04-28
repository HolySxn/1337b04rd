package service

import (
	"context"
	"imgBoard/internal/core/domain"
	"imgBoard/internal/port"
	"log/slog"
)

type PostService struct {
	repo   port.PostRepo
	logger *slog.Logger
}

func NewPostService(logger *slog.Logger, repo port.PostRepo) *PostService {
	return &PostService{
		repo:   repo,
		logger: logger,
	}
}

func (s *PostService) AddPost(ctx context.Context, post domain.Post) (int, error) {
	s.logger.Debug("Adding post", "post", post)

	id, err := s.repo.AddPost(ctx, post)
	if err != nil {
		s.logger.Error("Failed to add post", "error", err)
		return 0, err
	}

	s.logger.Info("Post added", "post_id", id)
	return id, nil
}

func (s *PostService) GetAllUnarchivedPosts(ctx context.Context) ([]domain.Post, error) {
	s.logger.Debug("Getting all posts")

	posts, err := s.repo.GetAllUnarchivedPosts(ctx)
	if err != nil {
		s.logger.Error("Failed to get all posts", "error", err)
		return nil, err
	}

	if len(posts) == 0 {
		s.logger.Warn("No posts found")
		return nil, nil
	}

	s.logger.Info("All posts retrieved", "post_count", len(posts))
	return posts, nil
}

func (s *PostService) GetAllArchivedPosts(ctx context.Context) ([]domain.Post, error) {
	s.logger.Debug("Getting all archived posts")

	posts, err := s.repo.GetAllArchivedPosts(ctx)
	if err != nil {
		s.logger.Error("Failed to get all archived posts", "error", err)
		return nil, err
	}

	if len(posts) == 0 {
		s.logger.Warn("No archived posts found")
		return nil, nil
	}

	s.logger.Info("All archived posts retrieved", "post_count", len(posts))
	return posts, nil
}

func (s *PostService) GetPost(ctx context.Context, id string) (*domain.Post, error) {
	s.logger.Debug("Getting post", "post_id", id)

	post, err := s.repo.GetPost(ctx, id)
	if err != nil {
		s.logger.Error("Failed to get post", "error", err)
		return nil, err
	}

	s.logger.Info("Post retrieved", "post_id", id)
	return post, nil
}

