package run

import (
	"fmt"
	"os"
)

func validateFiles() error {
	if _, err := os.Lstat(sourceDir); err != nil {
		return fmt.Errorf("directory %s does not exist - %w", sourceDir, err)
	}
	if _, err := os.Lstat(outDir); err != nil {
		return fmt.Errorf("directory %s does not exist - %w", outDir, err)
	}
	if _, err := os.Lstat(variablesFile); err != nil {
		return fmt.Errorf("file %s does not exist - %w", variablesFile, err)
	}
	if _, err := os.Lstat(variablesFolder); err != nil {
		return fmt.Errorf("directory %s does not exist - %w", variablesFolder, err)
	}

	return nil
}
