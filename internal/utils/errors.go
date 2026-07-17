package utils

import "fmt"

type FileReadError struct {
	Message string
}

func (e *FileReadError) Error() string {
	return fmt.Sprintf("FileNotFoundError: %v\n", e.Message)
}
