package creator

import (
	"fmt"
	"os"
)

// writeToFile writes data to a file
func writeToFile(path string, data []byte) error {
	file, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("creating file: %w", err)
	}
	defer file.Close()

	if _, err := file.Write(data); err != nil {
		return fmt.Errorf("writing to file: %w", err)
	}

	return nil
}
