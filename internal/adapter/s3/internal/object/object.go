package object

import (
	"errors"
	"io"
	"os"
	"path"

	"imgBoard/internal/adapter/s3/internal/utils"
)

var (
	ErrInternalServerError = errors.New("internal server error")
	ErrObjectNotFound      = errors.New("object not found")
)

// PutObject stores the given data as an object at the specified directory path.
// It creates a new file, writes the data to it, and returns the HTTP status code and a message.
func PutObject(data []byte, dir string) error {
	// Create the file at the specified path
	file, err := os.Create(dir)
	if err != nil {
		return ErrInternalServerError
	}
	defer file.Close()

	// Write the provided data to the file
	_, err = file.Write(data)
	if err != nil {
		return ErrInternalServerError
	}

	return nil
}

// GetObject retrieves the data of an object from the specified directory path.
// It opens the file, reads its content, and returns the data along with the HTTP status code.
func GetObject(dir string) ([]byte, error) {
	file, err := os.Open(dir)
	if err != nil {
		return nil, ErrInternalServerError
	}
	data, err := io.ReadAll(file)
	if err != nil {
		return nil, ErrInternalServerError
	}
	return data, nil
}

// DeleteObject deletes an object with the specified name from the directory.
// It checks for the object in the metadata file ("objects.csv") before deleting it from disk
// and removing its metadata record.
func DeleteObject(name, dir string) error {
	// Check if the object exists by searching for it in "objects.csv"
	if flag, index, _ := utils.FindName(path.Join(dir, "objects.csv"), name); flag {
		// Remove the object file from the directory
		err := os.Remove(path.Join(dir, name))
		if err != nil {
			return ErrInternalServerError
		}

		// Remove the object's entry from "objects.csv"
		err = utils.UpdateCSV(path.Join(dir, "objects.csv"), "delete", index, nil)
		if err != nil {
			return ErrInternalServerError
		}

		return nil
	} else {
		return ErrObjectNotFound
	}
}
