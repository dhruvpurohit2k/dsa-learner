package tools

import (
	"os"
	"path/filepath"
)

func ListFiles(workingDir, path string) ([]string, error) {
	fullPath := filepath.Join(workingDir, path)
	filesList, err := os.ReadDir(fullPath)
	if err != nil {
		return nil, err
	}
	files := make([]string, 0, len(filesList))
	for _, file := range filesList {
		files = append(files, file.Name())
	}
	return files, nil
}
