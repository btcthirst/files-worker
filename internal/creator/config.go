package creator

import (
	"encoding/json"
	"fmt"
	"os"
)

// Config defines the configuration for document generation
type Config struct {
	XlsxCount       int `json:"xlsx_count"`
	DocxCount       int `json:"docx_count"`
	PdfCount        int `json:"pdf_count"`
	RowsPerDocument int `json:"rows_per_document"`
}

// LoadConfig loads configuration from a JSON file
func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading config file: %w", err)
	}

	var config Config
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("parsing config JSON: %w", err)
	}

	// Validate config
	if config.RowsPerDocument <= 0 {
		config.RowsPerDocument = 10 // default value
	}

	return &config, nil
}

// DefaultConfig returns a default configuration
func DefaultConfig() *Config {
	return &Config{
		XlsxCount:       3,
		DocxCount:       4,
		PdfCount:        2,
		RowsPerDocument: 10,
	}
}
