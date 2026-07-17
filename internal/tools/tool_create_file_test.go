package tools

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCreateFile(t *testing.T) {
	tmpDir := t.TempDir()
	targetFolder := "subFolder"
	os.MkdirAll(filepath.Join(tmpDir, targetFolder), 0755)
	tests := []struct {
		name              string
		working_dir, path,filename string
		content []byte
		expected          []byte
	}{
		{"Create file in root directory",
			tmpDir,
			".",
			"root_file",
			[]byte("We created a file in the root dir"),
			[]byte("We created a file in the root dir"),
		},
		{
			"Create file in the subroot directory",
			tmpDir,
			targetFolder,
			"subroot_file",
			[]byte("We created a file in the subroot dir"),
			[]byte("We created a file in the subroot dir"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := CreateFile(tt.working_dir, tt.path,tt.filename,tt.content)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			content, err := os.ReadFile(filepath.Join(tt.working_dir,tt.path,tt.filename))
			if err != nil {
				t.Fatalf("err while reading content from created file : %v",err)
			}
			if string(content) != string(tt.expected){
				t.Errorf("expected %v, got %v", string(tt.expected), string(content))
			}
		})
	}
}
