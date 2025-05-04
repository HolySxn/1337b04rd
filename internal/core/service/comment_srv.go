package service

import (
	"context"
	"log/slog"

	"imgBoard/internal/core/domain"
	"imgBoard/internal/port"
)

type CommentService struct {
	commentRepo port.CommentRepo
	storage     port.Storage
	logger      *slog.Logger
}

func NewCommentService(commentRepo port.CommentRepo, storage port.Storage, logger *slog.Logger) *CommentService {
	return &CommentService{
		commentRepo: commentRepo,
		storage:     storage,
		logger:      logger,
	}
}

func (s *CommentService) GetAllComments(ctx context.Context, postID string) ([]domain.Comment, error) {
	comments, err := s.commentRepo.GetAllComments(ctx, postID)
	if err != nil {
		s.logger.Error("Failed to get comments", "error", err)
		return nil, err
	}

	return comments, nil
}

func (s *CommentService) AddComment(ctx context.Context, commentRequest domain.AddCommentRequest) error {
	var filePath string
	var err error
	if len(commentRequest.FileData) != 0 {
		filePath, err = s.storage.PutObject("comments", ctx.Value("session_id").(string), commentRequest.FileData, commentRequest.FileType)
		if err != nil {
			s.logger.Error("Failed to upload file", "error", err)
			return err
		}
	}

	comment := domain.Comment{
		PostID:    commentRequest.PostID,
		Content:   commentRequest.Content,
		FileURL:   filePath,
		SessionID: ctx.Value("session_id").(string),
	}

	if commentRequest.ParentID != "" {
		comment.ParentID = &commentRequest.ParentID
	}

	_, err = s.commentRepo.AddComment(ctx, comment)
	if err != nil {
		s.logger.Error("Failed to add comment", "error", err)
		return err
	}

	return nil
}
