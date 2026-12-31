package app

import (
	"bufio"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var sourceDir = "source"
var outDir = "out"
var variablesFile = "variables.txt"
var variablesFolder = "variables"
var re = regexp.MustCompile(`@([^@]+)@`)

func Setup() {
	err := validateFiles()
	if err != nil {
		log.Fatal(err)
	}
	parseFiles()
	fmt.Println(lookupFile("test1.html"))
}

func validateFiles() error {
	if _, err := os.Lstat(sourceDir); err != nil {
		return fmt.Errorf("validate %s: %w", sourceDir, err)
	}
	if _, err := os.Lstat(outDir); err != nil {
		return fmt.Errorf("validate %s: %w", sourceDir, err)
	}
	if _, err := os.Lstat(variablesFile); err != nil {
		return fmt.Errorf("validate %s: %w", sourceDir, err)
	}

	return nil
}

func parseFiles() {
	fmt.Println(sourceDir)

	err := filepath.WalkDir(sourceDir, func(path string, d fs.DirEntry, err error) error {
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

func parseFile(sourcePath string) {
	sourceName := filepath.Base(sourcePath)

	sourceFile, err := os.Open(sourcePath)
	if err != nil {
		log.Fatal(err)
	}
	defer sourceFile.Close()

	fmt.Printf("Parsing %s\n", sourcePath)

	scanner := bufio.NewScanner(sourceFile)
	lineNumber := 0

	outFile, err := os.Create(filepath.Join(outDir, sourceName))
	if err != nil {
		log.Fatal(err)
	}
	defer outFile.Close()

	writer := bufio.NewWriter(outFile)
	defer writer.Flush()

	for scanner.Scan() {
		lineNumber++
		text := scanner.Text()

		updatedLine := re.ReplaceAllStringFunc(text, func(fullMatch string) string {
			extracted := re.FindStringSubmatch(fullMatch)[1]
			calculation := calculateKey(extracted)

			fmt.Printf("Line %d: %s --> '%s'\n", lineNumber, extracted, calculation)

			return calculation
		})

		if _, err := fmt.Fprintln(writer, updatedLine); err != nil {
			log.Fatal(err)
		}
	}
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}
}

func calculateKey(key string) string {
	if strings.Contains(key, ".") {
		content, err := lookupFile(key)
		if err != nil {
			fmt.Println(err)
		}
		return content
	} else {
		content, err := lookupKey(key)
		if err != nil {
			fmt.Println(err)
		}
		return content
	}
}

func lookupKey(variable string) (string, error) {
	file, err := os.Open(variablesFile)
	if err != nil {
		log.Fatal(err)
	}

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		if line == "" {
			continue
		}

		key, val, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}

		if key == variable {
			return val, nil
		}
	}
	if err := scanner.Err(); err != nil {
		return "<!-- Error Scanning File -->", fmt.Errorf("error scanning file - %w", err)
	}

	return "<!-- Variable does Not Exist -->", fmt.Errorf("variable !%s! does not exist at %s - %w", variable, variablesFile, err)
}

func lookupFile(fileName string) (string, error) {
	path := filepath.Join(variablesFolder, fileName)

	_, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return "<!-- File does Not Exist -->", fmt.Errorf("file does not exist at %s: %w", path, err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return "<!-- Failed to Read File -->", fmt.Errorf("failed to read file at %s - %w", path, err)
	}

	content := string(data)
	return content, nil
}
