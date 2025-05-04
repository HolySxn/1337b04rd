package s3storage

import (
	"errors"
	"net/http"
	"path"
	"strconv"
	"time"

	"imgBoard/internal/adapter/s3/internal/object"
	"imgBoard/internal/adapter/s3/internal/utils"
)

// // ObjectHandler handles requests for object-related operations in a bucket.
// // It takes a directory path as an argument and returns an http.HandlerFunc
// // to manage different HTTP methods (PUT, GET, DELETE) for object-related actions.
// func ObjectHnadler(dir string) http.HandlerFunc {
// 	return func(w http.ResponseWriter, r *http.Request) {
// 		// Extract bucket name from the URL path
// 		bucket_name := r.PathValue("BucketName")

// 		// Verify if the bucket exists by checking "buckets.csv"
// 		if f, _, _ := utils.FindName(path.Join(dir, "buckets.csv"), bucket_name); !f {
// 			utils.XMLResponse(w, http.StatusNotFound,
// 				utils.Error{
// 					Code:     http.StatusText(http.StatusNotFound),
// 					Message:  "Bucket is not found",
// 					Resource: r.URL.Path,
// 				})
// 			return
// 		}

// 		// Extract object name from the URL path
// 		object_name := r.PathValue("ObjectName")
// 		switch r.Method {
// 		case http.MethodPut:
// 			// Validate object name
// 			if !utils.IsValidObjectName(object_name) {
// 				utils.XMLResponse(w, http.StatusBadRequest,
// 					utils.Error{
// 						Code:     http.StatusText(http.StatusBadRequest),
// 						Message:  "Invalid object name",
// 						Resource: r.URL.Path,
// 					})
// 				return
// 			}

// 			// Call ObjectPut to handle object upload
// 			ObjectPut(w, r, dir, bucket_name, object_name)
// 		case http.MethodGet:
// 			// Check if object exists by searching in "objects.csv"
// 			csv_dir := path.Join(dir, bucket_name, "objects.csv")
// 			if f, _, record := utils.FindName(csv_dir, object_name); f {
// 				// Retrieve object data
// 				data, status := object.GetObject(path.Join(dir, bucket_name, object_name))
// 				if status != http.StatusOK {
// 					utils.XMLResponse(w, http.StatusInternalServerError,
// 						utils.Error{
// 							Code:     http.StatusText(http.StatusInternalServerError),
// 							Message:  "Can not get object",
// 							Resource: r.URL.Path,
// 						})
// 					return
// 				}

// 				// Write object data to response
// 				w.Header().Set("Key", record[0])
// 				w.Header().Set("Content-Legth", strconv.Itoa(len(data)))
// 				w.Header().Set("Last-Modified", record[3])
// 				w.WriteHeader(status)
// 				w.Write(data)
// 			} else {
// 				// If object is not found, respond with 404 Not Found
// 				utils.XMLResponse(w, http.StatusNotFound,
// 					utils.Error{
// 						Code:     http.StatusText(http.StatusNotFound),
// 						Message:  "Object is not found",
// 						Resource: r.URL.Path,
// 					})
// 				return
// 			}
// 		case http.MethodDelete:
// 			// Attempt to delete the object
// 			status, message := object.DeleteObject(object_name, path.Join(dir, bucket_name))
// 			if status != http.StatusOK {
// 				utils.XMLResponse(w, status,
// 					utils.Error{
// 						Code:     http.StatusText(status),
// 						Message:  message,
// 						Resource: r.URL.Path,
// 					})
// 				return
// 			}

// 			// Update bucket's metadata in "buckets.csv" upon deletion
// 			bucket_dir := path.Join(dir, "buckets.csv")
// 			_, index, record := utils.FindName(bucket_dir, bucket_name)
// 			record[2] = time.Now().Format("2006-01-02 15:04:05 MST")
// 			if utils.IsEmptyCSV(path.Join(dir, bucket_name, "objects.csv")) {
// 				record[3] = "InActive"
// 			}
// 			err := utils.UpdateCSV(bucket_dir, "update", index, record)
// 			if err != nil {
// 				utils.XMLResponse(w, http.StatusInternalServerError,
// 					utils.Error{
// 						Code:     http.StatusText(http.StatusInternalServerError),
// 						Message:  "Can not update buckets metadata",
// 						Resource: r.URL.Path,
// 					})
// 				return
// 			}

// 			// Respond with a confirmation message in XML format
// 			w.Header().Set("Connetction", "Close")
// 			w.Header().Set("Content-Lenght", "0")
// 			utils.XMLResponse(w, status, utils.DeleteResult{Message: message, Key: object_name})
// 		default:
// 			// Respond with 405 Method Not Allowed for unsupported HTTP methods
// 			utils.XMLResponse(w, http.StatusMethodNotAllowed,
// 				utils.Error{
// 					Code:     http.StatusText(http.StatusMethodNotAllowed),
// 					Message:  "Method" + r.Method + "is not allowed",
// 					Resource: r.Method,
// 				})
// 		}
// 	}
// }

// ObjectPut handles the uploading of an object to a specified bucket.
// It writes the object data to the appropriate location and updates metadata in CSV files.
func (s *S3Storage) putObject(bucket_name, object_name string, data []byte) error {
	if !utils.IsValidObjectName(object_name) {
		return errors.New("invalid object name")
	}

	// Define the path where the object data will be stored
	object_dir := path.Join(s.dir, bucket_name, object_name)

	// Store the object data using object.PutObject
	err := object.PutObject(data, object_dir)
	if err != nil {
		s.logger.Error("Failed to put object", "error", err)
		return err
	}

	// Record object metadata in "objects.csv" for the specified bucket
	csv_dir := path.Join(s.dir, bucket_name, "objects.csv")
	record := []string{
		object_name,
		strconv.Itoa(len(data)),
		http.DetectContentType(data),
		time.Now().Format("2006-01-02 15:04:05 MST"),
	}

	// Check if the object already exists in "objects.csv" to update or add
	if f, index, _ := utils.FindName(csv_dir, object_name); f {
		// Update existing object entry
		err = utils.UpdateCSV(csv_dir, "update", index, record)
		if err != nil {
			s.logger.Error("Failed to update object metadata", "error", err)
			return err
		}
	} else {
		// Write new object entry to CSV
		err = utils.WriteCSV(csv_dir, record)
		if err != nil {
			s.logger.Error("Failed to write object metadata", "error", err)
			return err
		}
	}

	// Update bucket metadata in "buckets.csv" after object creation
	bucket_dir := path.Join(s.dir, "buckets.csv")
	_, index, record := utils.FindName(bucket_dir, bucket_name)
	record[2] = time.Now().Format("2006-01-02 15:04:05 MST")
	if record[3] == "InActive" {
		record[3] = "Active"
	}
	err = utils.UpdateCSV(bucket_dir, "update", index, record)
	if err != nil {
		s.logger.Error("Failed to update bucket metadata", "error", err)
		return err
	}

	return nil
}

func (s *S3Storage) PutObject(bucketName, userID string, data []byte, dataType string) (string, error) {
	objectName := utils.GenerateObjectName(bucketName, userID)
	objectName += dataType
	s.logger.Debug("Uploading object", "layer", "s3storage", "object_name", objectName)
	err := s.putObject(bucketName, objectName, data)
	if err != nil {
		s.logger.Error("Failed to put post object", "error", err)
		return "", err
	}

	url := path.Join("/static/storage", bucketName, objectName)
	return url, nil
}

// func (s *S3Storage) GetObject(bucketName, objectName string) ([]byte, error) {
// 	objectPath := path.Join(s.dir, bucketName, objectName)
// 	data, err := object.GetObject(objectPath)
// 	if err != nil {
// 		s.logger.Error("Failed to get object", "error", err)
// 		return nil, err
// 	}
// 	return data, nil
// }
