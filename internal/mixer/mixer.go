package mixer

import (
	"fmt"
	"log"
	"path/filepath"
)

// Mixer orchestrates the file mixing process
type Mixer struct {
	inputDir  string
	outputDir string
	parsers   []DocumentParser
	analyzer  *Analyzer
	merger    *Merger
}

// NewMixer creates a new mixer
func NewMixer(inputDir, outputDir string) *Mixer {
	return &Mixer{
		inputDir:  inputDir,
		outputDir: outputDir,
		parsers: []DocumentParser{
			NewXLSXParser(),
			NewTXTParser(),
			NewPDFParser(),
			NewDOCXParser(),
		},
		analyzer: NewAnalyzer(),
		merger:   NewMerger(),
	}
}

// Run executes the mixing process
func (m *Mixer) Run() error {
	log.Printf("Starting file mixer...")
	log.Printf("Input directory: %s", m.inputDir)
	log.Printf("Output directory: %s", m.outputDir)

	// Step 1: Scan directory
	scanner := NewScanner(m.inputDir)
	files, err := scanner.Scan()
	if err != nil {
		return fmt.Errorf("scanning directory: %w", err)
	}

	log.Printf("Found %d document files", len(files))

	// Step 2: Generate structure file
	structurePath := filepath.Join(m.outputDir, "structure.txt")
	if err := scanner.GenerateStructure(structurePath); err != nil {
		return fmt.Errorf("generating structure: %w", err)
	}
	log.Printf("Generated structure file: %s", structurePath)

	// Step 3: Parse all documents
	allRecords := make([]*PersonData, 0)

	for _, filePath := range files {
		log.Printf("Processing: %s", filepath.Base(filePath))

		tableData, err := m.parseFile(filePath)
		if err != nil {
			log.Printf("  Warning: failed to parse %s: %v", filepath.Base(filePath), err)
			continue
		}

		if tableData == nil || len(tableData.Rows) == 0 {
			log.Printf("  No data found in %s", filepath.Base(filePath))
			continue
		}

		log.Printf("  Found %d rows", len(tableData.Rows))

		// Convert to PersonData
		records := m.analyzer.NormalizeTableData(tableData)
		allRecords = append(allRecords, records...)
	}

	log.Printf("Total records extracted: %d", len(allRecords))

	// Step 4: Merge with deduplication
	for _, record := range allRecords {
		m.merger.Add(record)
	}

	mergedRecords := m.merger.GetRecords()
	log.Printf("Unique records after deduplication: %d", len(mergedRecords))

	// Step 5: Write output
	outputPath := filepath.Join(m.outputDir, "merged_output.xlsx")
	if err := m.merger.WriteToXLSX(outputPath); err != nil {
		return fmt.Errorf("writing output: %w", err)
	}

	log.Printf("Generated merged file: %s", outputPath)
	log.Printf("File mixing completed successfully!")

	return nil
}

// parseFile parses a file using appropriate parser
func (m *Mixer) parseFile(filePath string) (*TableData, error) {
	for _, parser := range m.parsers {
		if parser.Supports(filePath) {
			return parser.Parse(filePath)
		}
	}
	return nil, fmt.Errorf("no parser found for file: %s", filePath)
}
