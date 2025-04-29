package s3storage

import (
	"imgBoard/internal/adapter/s3/internal/utils"
	"log/slog"
)

type S3Storage struct {
	logger *slog.Logger
	dir   string
}

func NewS3(logger *slog.Logger, dir string) *S3Storage {
	storage := &S3Storage{
		logger: logger,
		dir: dir,
	}
	err := storage.initS3()
	if err != nil {
		storage.logger.Error("Failed to initialize S3 storage", "error", err)
		return nil
	}
	return storage
}

func (s *S3Storage) initS3() error{
	err := utils.CreateStorage(s.dir)
	if err != nil {
		s.logger.Error("Failed to create storage", "error", err)
		return err
	}

	err = s.initBucket("posts")
	if err != nil {
		s.logger.Error("Failed to create posts bucket", "error", err)
		return err
	}

	err = s.initBucket("comments")
	if err != nil {
		s.logger.Error("Failed to create comments bucket", "error", err)
		return err
	}

	return nil
}
