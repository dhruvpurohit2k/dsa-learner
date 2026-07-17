package tools

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestReadFile(t *testing.T) {
	tmpDir := t.TempDir()
	os.WriteFile(filepath.Join(tmpDir, "root_file1"), []byte("This is content inside of root_file1"), 0644)
	targetFolder := "subFolder"
	os.MkdirAll(filepath.Join(tmpDir, targetFolder), 0755)
	os.WriteFile(filepath.Join(tmpDir, targetFolder, "sub_folder_file1"), []byte("This is content inside of sub_folder_file1"), 0644)
	tests := []struct {
		name              string
		working_dir, path string
		expected          []byte
	}{
		{"Read root file",
			tmpDir,
			"root_file1",
			[]byte("This is content inside of root_file1"),
		},
		{
			"Read sub folder file",
			tmpDir,
			filepath.Join(targetFolder, "sub_folder_file1"),
			[]byte("This is content inside of sub_folder_file1"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := ReadFile(tt.working_dir, tt.path)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !reflect.DeepEqual(result, tt.expected) {
				t.Errorf("expected %v, got %v", tt.expected, result)
			}
		})
	}
}
