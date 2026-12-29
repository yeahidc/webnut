package run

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
		return lookupFile(key)
	}
	return lookupKey(key)
}

func lookupKey(variable string) string {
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
			return val
		}
	}
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	return "<!-- Variable does Not Exist -->"
}

func lookupFile(fileName string) string {
	path := filepath.Join(variablesFolder, fileName)

	_, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return "<!-- File does Not Exist -->"
	}
	data, err := os.ReadFile(path)
	if err != nil {
		log.Fatal(err)
	}

	content := string(data)
	return content
}
