package port

import (
	"context"

	"imgBoard/internal/core/domain"
)

type CommentRepo interface {
	GetAllComments(ctx context.Context, postID string) ([]domain.Comment, error)
	AddComment(ctx context.Context, comment domain.Comment) (string, error)
}

type CommentService interface {
	GetAllComments(ctx context.Context, postID string) ([]domain.Comment, error)
	AddComment(ctx context.Context, comment domain.AddCommentRequest) error
}
