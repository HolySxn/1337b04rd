package s3storage

import (
	"log/slog"

	"imgBoard/internal/adapter/s3/internal/bucket"
	"imgBoard/internal/adapter/s3/internal/utils"
)

type S3Storage struct {
	logger *slog.Logger
	dir    string
}

func NewS3(logger *slog.Logger, dir string) *S3Storage {
	storage := &S3Storage{
		logger: logger,
		dir:    dir,
	}
	err := storage.initS3()
	if err != nil {
		storage.logger.Error("Failed to initialize S3 storage", "error", err)
		return nil
	}
	return storage
}

func (s *S3Storage) initS3() error {
	err := utils.CreateStorage(s.dir)
	if err != nil {
		s.logger.Error("Failed to create storage", "error", err)
		return err
	}
	s.logger.Info("Storage created successfully", "path", s.dir)

	err = s.initBucket("posts")
	if err != nil && err != bucket.ErrBucketAlreadyExists {
		s.logger.Error("Failed to create posts bucket", "error", err)
		return err
	}
	s.logger.Info("Posts bucket initialized successfully")

	err = s.initBucket("comments")
	if err != nil && err != bucket.ErrBucketAlreadyExists {
		s.logger.Error("Failed to create comments bucket", "error", err)
		return err
	}
	s.logger.Info("Comments bucket initialized successfully")

	return nil
}
