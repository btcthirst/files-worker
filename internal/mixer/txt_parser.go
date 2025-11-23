package mixer

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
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

// parseTableRow splits a table row by delimiter (| or multiple spaces)
func parseTableRow(line string) []string {
	// Check if line uses pipe delimiter
	if strings.Contains(line, "|") {
		parts := strings.Split(line, "|")
		result := make([]string, 0)
		for _, part := range parts {
			trimmed := strings.TrimSpace(part)
			if trimmed != "" {
				result = append(result, trimmed)
			}
		}
		return result
	}

	// Otherwise split by multiple spaces (2 or more)
	re := regexp.MustCompile(`\s{2,}`)
	parts := re.Split(line, -1)
	result := make([]string, 0)
	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		if trimmed != "" {
			result = append(result, trimmed)
		}
	}
	return result
}

// hasDelimiter checks if line has table delimiters
func hasDelimiter(line string) bool {
	return strings.Contains(line, "|") || regexp.MustCompile(`\s{2,}`).MatchString(line)
}

// isSeparatorLine checks if line is a separator (dashes, equals)
func isSeparatorLine(line string) bool {
	trimmed := strings.TrimSpace(line)
	if len(trimmed) == 0 {
		return false
	}

	// Check if line consists mostly of separator characters
	separatorChars := 0
	for _, ch := range trimmed {
		if ch == '-' || ch == '=' || ch == '_' || ch == '│' || ch == ' ' {
			separatorChars++
		}
	}

	return float64(separatorChars)/float64(len(trimmed)) > 0.8
}
