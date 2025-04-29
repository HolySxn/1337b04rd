package s3storage

import (
	"imgBoard/internal/adapter/s3/internal/bucket"
	"imgBoard/internal/adapter/s3/internal/utils"
)

func (s *S3Storage) initBucket(bucketName string) error {
	err := bucket.CreateBucket(bucketName, s.dir)
	if err != nil {
		s.logger.Debug("Failed to create bucket", "bucket", bucketName, "error", err)
		return err
	}

	err = utils.CreateCSV(s.dir + "/" + bucketName + "/objects.csv")
	if err != nil {
		s.logger.Debug("Failed to create objects.csv", "bucket", bucketName, "error", err)
		return err
	}

	err = utils.WriteCSV(s.dir+"/"+bucketName+"/objects.csv", []string{"ObjectKey", "Size", "ContentType", "LastModified"})
	if err != nil {
		s.logger.Debug("Failed to write header to objects.csv", "bucket", bucketName, "error", err)
		return err
	}
	return nil
}
