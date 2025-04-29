package utils

import (
	"fmt"
	"time"
)

func GenerateObjectName(bucketName, userID string) string {
	timestamp := time.Now().Format("20060102150405")
	return fmt.Sprintf("%s_%s_%s", bucketName, userID, timestamp)
	// Example: "mybucket_user123_20250429123045_myfile.txt"
}
