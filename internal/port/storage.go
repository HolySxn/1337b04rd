package port

type Storage interface {
	PutObject(bucketName, userID string, data []byte, dataType string) (string, error)
}
