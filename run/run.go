package run

import (
	"os"
	"path/filepath"
	"errors"
	"io/fs"
	"fmt"
	"encoding/json"
	"log"
	"strings"
)

type Config struct {
	SourceFile string `json:"sourceFolder"`
}

func Setup() {
	wd, _ := os.Getwd()

	if !validateFile(filepath.Join(wd, "config.json")) {
		log.Fatal("File is not validated")
	}

	file, err := os.Open("config.json")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	var cfg Config
	if err := json.NewDecoder(file).Decode(&cfg); err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Source: %s\n", cfg.SourceFile)
	
	ParseHtml(filepath.Join(wd, os.Getenv("SOURCE_FOLDER")))
}

func ParseHtml(sourceFolder string) {
	fmt.Println(sourceFolder)

	err := filepath.WalkDir(sourceFolder, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		fmt.Println(path)
		return nil
	})

	if err != nil {
		log.Fatal(err)
	}
}

func validateFile(dir string) bool {
	_, err := os.Stat(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return false
	}

	file, err := os.Open("config.json")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	var cfg Config
	if err := json.NewDecoder(file).Decode(&cfg); err != nil {
		log.Fatal(err)
	}

	if strings.TrimSpace(cfg.SourceFile) == "" {
		return false
	}

	return true
}