package run

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"regexp"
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

	parseAllFiles(filepath.Join(wd, os.Getenv("SOURCE_FOLDER")))
}

func parseAllFiles(sourceFolder string) {
	fmt.Println(sourceFolder)

	err := filepath.WalkDir(sourceFolder, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		fmt.Println(path)
		if strings.Contains(path, ".html") {
			parseFile(path)
		}

		return nil
	})

	if err != nil {
		log.Fatal(err)
	}
}

func parseFile(sourceFile string) {
	sourceFileName := filepath.Base(sourceFile)

	file, err := os.Open(sourceFile)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	fmt.Printf("Parsing %s\n", sourceFile)

	re := regexp.MustCompile(`@([^@]+)@`)

	scanner := bufio.NewScanner(file)
	lineNumber := 0

	for scanner.Scan() {
		lineNumber++
		line := scanner.Text()

		matches := re.FindAllStringSubmatch(line, -1)
		for _, match := range matches {
			fmt.Printf("Line %d Extracted: %s\n", lineNumber, match[1])
		}
	}
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Creating file %s\n", sourceFileName)
	writeFile(sourceFileName)
}

func writeFile(fileName string) {
	outDir := os.Getenv("OUT_FOLDER")
	outFile, err := os.Create(filepath.Join(outDir, fileName))
	if err != nil {
		log.Fatal(err)
	}
	defer outFile.Close()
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
