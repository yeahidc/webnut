package run

import (
	"bufio"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

func parseFiles() error {
	fmt.Println(sourceDir)

	err := filepath.WalkDir(sourceDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		fmt.Println(path)
		if strings.Contains(path, ".html") {
			err := parseFile(path)
			if err != nil {
				return err
			}
		}

		return nil
	})

	if err != nil {
		return fmt.Errorf("error walking through source directory - %w", err)
	}

	return nil
}

func parseFile(sourcePath string) error {
	sourceName := filepath.Base(sourcePath)

	sourceFile, err := os.Open(sourcePath)
	if err != nil {
		return fmt.Errorf("error opening %s - %w", sourcePath, err)
	}
	defer sourceFile.Close()

	fmt.Printf("Parsing %s\n", sourcePath)

	scanner := bufio.NewScanner(sourceFile)
	lineNumber := 0

	outPath := filepath.Join(outDir, sourceName)
	outFile, err := os.Create(outPath)
	if err != nil {
		return fmt.Errorf("error creating %s - %w", outPath, err)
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
			return fmt.Errorf("error writing to %s on line %d - %w", outPath, lineNumber, err)
		}
	}
	if err := scanner.Err(); err != nil {
		return fmt.Errorf("error scanning through %s - %w", sourcePath, err)
	}

	return nil
}
