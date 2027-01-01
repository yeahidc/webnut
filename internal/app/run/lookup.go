package run

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func lookupKey(variable string) (string, error) {
	file, err := os.Open(variablesFile)
	if err != nil {
		return "<!-- Error Opening Variables File -->", fmt.Errorf("error opening variables file - %w", err)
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
		return "<!-- Error Scanning Variables File -->", fmt.Errorf("error scanning variables file - %w", err)
	}

	return "<!-- Variable does Not Exist -->", fmt.Errorf("variable !%s! does not exist at %s - %w", variable, variablesFile, err)
}

func lookupFile(fileName string) (string, error) {
	path := filepath.Join(variablesFolder, fileName)

	_, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return "<!-- File does Not Exist -->", fmt.Errorf("file does not exist at %s - %w", path, err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return "<!-- Failed to Read File -->", fmt.Errorf("failed to read file at %s - %w", path, err)
	}

	content := string(data)
	return content, nil
}
