package mixer

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// TXTParser parses text files with table data
type TXTParser struct{}

// NewTXTParser creates a new TXT parser
func NewTXTParser() *TXTParser {
	return &TXTParser{}
}

// Supports checks if file is TXT
func (p *TXTParser) Supports(filePath string) bool {
	return strings.ToLower(filepath.Ext(filePath)) == ".txt"
}

// Parse extracts table data from TXT file
func (p *TXTParser) Parse(filePath string) (*TableData, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("opening file: %w", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	lines := make([]string, 0)

	for scanner.Scan() {
		line := scanner.Text()
		// Skip empty lines and separator lines
		if strings.TrimSpace(line) != "" && !isSeparatorLine(line) {
			lines = append(lines, line)
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("reading file: %w", err)
	}

	// Skip title lines (lines without delimiters)
	startIdx := 0
	for startIdx < len(lines) && !hasDelimiter(lines[startIdx]) {
		startIdx++
	}

	if startIdx >= len(lines) || startIdx+1 >= len(lines) {
		return nil, fmt.Errorf("no table data found")
	}

	// Parse header row
	headerLine := lines[startIdx]
	headers := parseTableRow(headerLine)

	// Parse data rows
	tableData := &TableData{
		Headers: headers,
		Rows:    make([]map[string]string, 0),
		Source:  filePath,
	}

	for i := startIdx + 1; i < len(lines); i++ {
		values := parseTableRow(lines[i])
		if len(values) == 0 {
			continue
		}

		rowData := make(map[string]string)
		for j, header := range headers {
			if j < len(values) {
				rowData[header] = strings.TrimSpace(values[j])
			} else {
				rowData[header] = ""
			}
		}

		tableData.Rows = append(tableData.Rows, rowData)
	}

	return tableData, nil
}
