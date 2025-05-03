package service

import (
	"context"
	"log/slog"
	"time"

	"imgBoard/internal/port"
)

type Archiver struct {
	PostRepo port.PostRepo
	Logger      *slog.Logger
}

func (a *Archiver) Start(ctx context.Context) {
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			a.Logger.Info("Checking posts for archiving...")
			_ = a.archiveOldPosts(ctx)
		case <-ctx.Done():
			return
		}
	}
}

func (a *Archiver) archiveOldPosts(ctx context.Context) error {
	posts, err := a.PostRepo.GetAllUnarchivedPosts(ctx)
	if err != nil {
		a.Logger.Error("Failed to get unarchived posts", "error", err)
		return err
	}

	now := time.Now()

	for _, p := range posts {
		hasComments, err := a.PostRepo.HasComments(ctx, p.ID)
		if err != nil {
			a.Logger.Error("Failed to check comments", "postID", p.ID, "error", err)
			continue
		}

		if !hasComments {
			if now.Sub(p.CreatedAt) > 10*time.Minute {
				if err := a.PostRepo.ArchivePost(ctx, p.ID); err != nil {
					a.Logger.Error("Failed to archive post", "postID", p.ID, "error", err)
					continue
				}
				a.Logger.Info("Archived post without comments", "postID", p.ID)
			}
		} else {
			lastCommentTime, err := a.PostRepo.GetLastCommentTime(ctx, p.ID)
			if err != nil {
				a.Logger.Error("Failed to get last comment time", "postID", p.ID, "error", err)
				continue
			}

			if now.Sub(lastCommentTime) > 15*time.Minute {
				if err := a.PostRepo.ArchivePost(ctx, p.ID); err != nil {
					a.Logger.Error("Failed to archive post", "postID", p.ID, "error", err)
					continue
				}
				a.Logger.Info("Archived post with comments", "postID", p.ID)
			}
		}
	}

	return nil
}

