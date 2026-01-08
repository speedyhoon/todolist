package todolist

import (
	"log"
	"os"
)

// mkDir attempts to create the path supplied if it doesn't exist.
func mkDir(path string) error {
	info, err := os.Stat(path)
	if err != nil || !info.IsDir() {
		err = os.Mkdir(path, os.ModeDir)
		if err != nil {
			log.Printf("Unable to create directory %v %v", path, err)
		}
	}
	return err
}
