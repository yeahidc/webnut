package run

import (
	"os"
	"path/filepath"
	"errors"
	"io/fs"
	"fmt"
)

func Setup() {
	wd, _ := os.Getwd()

	_, err := os.Stat(filepath.Join(wd, "config.json"))
	if errors.Is(err, fs.ErrNotExist) {
		fmt.Println("File doesnt exist")
	}
}