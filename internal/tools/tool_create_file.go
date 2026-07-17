package tools
import (
	"path/filepath"
	"os"
)
func CreateFile(workingDir, relativePath, filename string, content []byte) error{
	fullpath := filepath.Join(workingDir,relativePath,filename)	
	err := os.WriteFile(fullpath,content,0644)
	if err != nil {
		return err
	}
	return nil
}
