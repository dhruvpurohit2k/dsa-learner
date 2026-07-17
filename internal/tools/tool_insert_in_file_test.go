package tools

import (
	"os"
	"path/filepath"
	"testing"
)

func TestInsertInFile(t *testing.T) {
	tmpDir := t.TempDir()
	targetFolder := "subFolder"
	os.MkdirAll(filepath.Join(tmpDir, targetFolder), 0755)
	os.WriteFile(filepath.Join(tmpDir,"rootfile"),[]byte("Line 1\nLine2\nLine3"),0644)
	os.WriteFile(filepath.Join(tmpDir,"rootfile2"),[]byte("Line 1\nLine2\nLine3"),0644)
	os.WriteFile(filepath.Join(tmpDir,"rootfile3"),[]byte("Line 1\nLine2\nLine3"),0644)
	os.WriteFile(filepath.Join(tmpDir,targetFolder,"subroot_file"),[]byte("Line 1\nLine2"),0644)
	tests := []struct {
		name              string
		working_dir,filepath string
		lineNumber int
		content []byte
		expected          []byte
	}{
		{"Create file in root directory",
			tmpDir,
			"rootfile",
			2,
			[]byte("A NEW LINE ADDED IN BETWEEN"),
			[]byte("Line 1\nA NEW LINE ADDED IN BETWEEN\nLine2\nLine3"),
		},
		{"Create file in root directory",
			tmpDir,
			"rootfile2",
			1,
			[]byte("START LINE"),
			[]byte("START LINE\nLine 1\nLine2\nLine3"),
		},
		{"Create file in root directory",
			tmpDir,
			"rootfile3",
			3,
			[]byte("A NEW LINE ADDED IN BETWEEN"),
			[]byte("Line 1\nLine2\nA NEW LINE ADDED IN BETWEEN\nLine3"),
		},
		{
			"Create file in the subroot directory",
			tmpDir,
			filepath.Join(targetFolder,"subroot_file"),
			3,
			[]byte("APPENDED A LINE"),
			[]byte("Line 1\nLine2\nAPPENDED A LINE"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := InsertInFile(tt.working_dir,tt.filepath,tt.content,tt.lineNumber)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			content, err := os.ReadFile(filepath.Join(tt.working_dir,tt.filepath))
			if err != nil {
				t.Fatalf("err while reading content from created file : %v",err)
			}
			if string(content) != string(tt.expected){
				t.Errorf("expected %v, got %v", string(tt.expected), string(content))
			}
		})
	}
}
