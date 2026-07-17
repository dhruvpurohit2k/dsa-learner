package tools

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func InsertInFile(workingDir,path string,content []byte, lineNumber int) error{
	fullpath := filepath.Join(workingDir,path)
	byteContent, err := os.ReadFile(fullpath)
	if err != nil {
		return err
	}
	originalLines := strings.Split(string(byteContent), "\n")
	insertLines := strings.Split(string(content),"\n")
	editedFile := make([]string,0,len(originalLines) + len(insertLines))

	lineNumber -= 1

	if lineNumber < 0 {
		lineNumber = 0
	}
	if lineNumber > len(originalLines){
		lineNumber = len(originalLines)
	}
	
	editedFile = append(editedFile, originalLines[0:lineNumber]...)
	editedFile = append(editedFile,insertLines...)
	editedFile = append(editedFile,originalLines[lineNumber:]...)

	err = os.WriteFile(fullpath,[]byte(strings.Join(editedFile, "\n")),0644)
	
	if err != nil {
		return fmt.Errorf("failed to write to file %v: %v",path,err.Error())
	}

	return err

}
