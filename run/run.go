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
var variables = "variables.txt"

func Setup() {
	parseAllFiles()
}

func parseAllFiles() {
	fmt.Println(sourceDir)

	_, err := os.Lstat(sourceDir)
	if err != nil {
		log.Fatal(err)
	}

	err = filepath.WalkDir(sourceDir, func(path string, d fs.DirEntry, err error) error {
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

var re = regexp.MustCompile(`@([^@]+)@`)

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

	_, err = os.Lstat(outDir)
	if err != nil {
		log.Fatal(err)
	}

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
			value := getValue(extracted)

			fmt.Printf("Line %d: %s --> %s\n", lineNumber, extracted, value)
			return value
		})

		if _, err := fmt.Fprintln(writer, updatedLine); err != nil {
			log.Fatal(err)
		}
	}
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}
}

func getValue(variable string) string {
	if _, err := os.Lstat(variables); errors.Is(err, os.ErrNotExist) {
		if _, err := os.Create(variables); err != nil {
			log.Fatal(err)
		}
	} else if err != nil {
		log.Fatal(err)
	}

	file, err := os.Open(variables)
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

	return ""
}
