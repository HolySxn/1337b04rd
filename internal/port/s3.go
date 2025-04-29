package port

type S3Storage interface {
	PutObject(bucketName, userID string, data []byte) (string, error)
}
