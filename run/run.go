package run

import (
	"bufio"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

func Setup() {
	wd, _ := os.Getwd()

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

	outDir := os.Getenv("OUT_FOLDER")
	outFile, err := os.Create(filepath.Join(outDir, sourceFileName))
	if err != nil {
		log.Fatal(err)
	}
	defer outFile.Close()

	writer := bufio.NewWriter(outFile)
	defer writer.Flush()

	for scanner.Scan() {
		lineNumber++
		line := scanner.Text()

		matches := re.FindAllStringSubmatch(line, -1)
		for _, match := range matches {
			fmt.Printf("Line %d Extracted: %s\n", lineNumber, match[1])
		}

		if _, err := fmt.Fprintln(writer, line); err != nil {
			log.Fatal(err)
		}
	}
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}
}
