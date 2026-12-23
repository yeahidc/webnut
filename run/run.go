package run

import (
	"os"
	"path/filepath"
	"errors"
	"io/fs"
	"fmt"
	"encoding/json"
	"log"
)

type Config struct {
	SourceFile string `json:"sourceFolder"`
}

func Setup() {
	wd, _ := os.Getwd()

	_, err := os.Stat(filepath.Join(wd, "config.json"))
	if errors.Is(err, fs.ErrNotExist) {
		fmt.Println("File doesnt exist")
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
}