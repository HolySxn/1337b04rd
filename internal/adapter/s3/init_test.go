package s3storage

import (
	"log/slog"
	"os"
	"testing"
)

func TestInit(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))
	storage := NewS3(logger, "./test_storage")
	if storage == nil {
		t.Fatal("Failed to initialize S3 storage")
	}
	defer os.RemoveAll("./test_storage")

	if _, err := os.Stat("./test_storage"); os.IsNotExist(err) {
		t.Fatalf("Storage directory was not created: %v", err)
	}
}
