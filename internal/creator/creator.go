package creator

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
)

// Creator orchestrates document generation
type Creator struct {
	config    *Config
	outputDir string
}

// NewCreator creates a new Creator instance
func NewCreator(configPath string, outputDir string) (*Creator, error) {
	config, err := LoadConfig(configPath)
	if err != nil {
		return nil, fmt.Errorf("loading config: %w", err)
	}

	return &Creator{
		config:    config,
		outputDir: outputDir,
	}, nil
}

// Run executes the document generation process
func (c *Creator) Run() error {
	// Ensure output directory exists
	if err := os.MkdirAll(c.outputDir, 0755); err != nil {
		return fmt.Errorf("creating output directory: %w", err)
	}

	log.Printf("Starting document generation...")
	log.Printf("Output directory: %s", c.outputDir)
	log.Printf("Configuration: %d XLSX, %d DOCX, %d PDF files with %d rows each",
		c.config.XlsxCount, c.config.DocxCount, c.config.PdfCount, c.config.RowsPerDocument)

	// Generate XLSX files
	if err := c.generateXLSXFiles(); err != nil {
		return fmt.Errorf("generating XLSX files: %w", err)
	}

	// Generate DOCX files
	if err := c.generateDOCXFiles(); err != nil {
		return fmt.Errorf("generating DOCX files: %w", err)
	}

	// Generate PDF files
	if err := c.generatePDFFiles(); err != nil {
		return fmt.Errorf("generating PDF files: %w", err)
	}

	log.Printf("Successfully generated all documents!")
	return nil
}

func (c *Creator) generateXLSXFiles() error {
	log.Printf("Generating %d XLSX files...", c.config.XlsxCount)

	for i := 0; i < c.config.XlsxCount; i++ {
		schema := GetSchemaByIndex(i)
		outputPath := GetOutputFileName(c.outputDir, "xlsx", i, schema)

		log.Printf("  Creating: %s", filepath.Base(outputPath))
		if err := GenerateXLSX(outputPath, schema, c.config.RowsPerDocument); err != nil {
			return fmt.Errorf("creating XLSX file %d: %w", i+1, err)
		}
	}

	return nil
}

func (c *Creator) generateDOCXFiles() error {
	log.Printf("Generating %d DOCX files...", c.config.DocxCount)

	for i := 0; i < c.config.DocxCount; i++ {
		schema := GetSchemaByIndex(i)
		outputPath := GetOutputFileName(c.outputDir, "docx", i, schema)

		log.Printf("  Creating: %s", filepath.Base(outputPath))
		if err := GenerateDOCX(outputPath, schema, c.config.RowsPerDocument); err != nil {
			return fmt.Errorf("creating DOCX file %d: %w", i+1, err)
		}
	}

	return nil
}

func (c *Creator) generatePDFFiles() error {
	log.Printf("Generating %d PDF files...", c.config.PdfCount)

	for i := 0; i < c.config.PdfCount; i++ {
		schema := GetSchemaByIndex(i)
		outputPath := GetOutputFileName(c.outputDir, "pdf", i, schema)

		log.Printf("  Creating: %s", filepath.Base(outputPath))
		if err := GeneratePDF(outputPath, schema, c.config.RowsPerDocument); err != nil {
			return fmt.Errorf("creating PDF file %d: %w", i+1, err)
		}
	}

	return nil
}
