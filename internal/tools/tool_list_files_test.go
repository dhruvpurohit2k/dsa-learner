package tools

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"
)

func TestListFiles(t *testing.T) {
	tmpDir := t.TempDir()
	os.WriteFile(filepath.Join(tmpDir, "root_file1"), nil, 0644)
	os.WriteFile(filepath.Join(tmpDir, "root_file2"), nil, 0644)
	targetFolder := "subFolder"
	os.MkdirAll(filepath.Join(tmpDir, targetFolder), 0755)
	os.WriteFile(filepath.Join(tmpDir, targetFolder, "sub_folder_file1"), nil, 0644)
	os.WriteFile(filepath.Join(tmpDir, targetFolder, "sub_folder_file2"), nil, 0644)
	os.WriteFile(filepath.Join(tmpDir, targetFolder, "sub_folder_file3"), nil, 0644)
	tests := []struct {
		name              string
		working_dir, path string
		expected          []string
	}{
		{"List Files in Root Folder",
			tmpDir,
			".",
			[]string{"subFolder", "root_file1", "root_file2"},
		},
		{
			"List Files in Sub Folder",
			tmpDir,
			targetFolder,
			[]string{"sub_folder_file1", "sub_folder_file2", "sub_folder_file3"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := ListFiles(tt.working_dir, tt.path)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			slices.Sort(result)
			slices.Sort(tt.expected)
			if !reflect.DeepEqual(result, tt.expected) {
				t.Errorf("expected %v, got %v", tt.expected, result)
			}
		})
	}
}
