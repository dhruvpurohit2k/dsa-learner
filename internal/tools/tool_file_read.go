package tools

import (
	"github.com/dhruvpurohit2k/dsa-learner/internal/utils"
	"os"
	"path/filepath"
)

func ReadFile(working_dir, relative_filepath string) ([]byte, error) {
	fullpath := filepath.Join(working_dir, relative_filepath)
	if _, err := os.Stat(fullpath); err != nil {
		return nil, &utils.FileReadError{Message: err.Error()}
	}
	content, err := os.ReadFile(fullpath)
	if err != nil {
		return nil, &utils.FileReadError{Message: err.Error()}
	}

	return content, nil
}
