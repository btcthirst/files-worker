package utils

import (
	"fmt"
	"os"
)

func CreateIfNotExists(path string) error {
	// Ensure output directory exists
	if err := os.MkdirAll(path, 0755); err != nil {
		return fmt.Errorf("creating output directory: %w", err)
	}

	return nil
}
