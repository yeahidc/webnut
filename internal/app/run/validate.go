package run

import (
	"fmt"
	"os"
)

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
