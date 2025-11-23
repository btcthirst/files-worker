package mixer

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/xuri/excelize/v2"
)

// XLSXParser parses Excel files
type XLSXParser struct{}

// NewXLSXParser creates a new XLSX parser
func NewXLSXParser() *XLSXParser {
	return &XLSXParser{}
}

// Supports checks if file is XLSX
func (p *XLSXParser) Supports(filePath string) bool {
	return strings.ToLower(filepath.Ext(filePath)) == ".xlsx"
}

// Parse extracts table data from XLSX file
func (p *XLSXParser) Parse(filePath string) (*TableData, error) {
	f, err := excelize.OpenFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("opening XLSX file: %w", err)
	}
	defer f.Close()

	// Get the first sheet
	sheets := f.GetSheetList()
	if len(sheets) == 0 {
		return nil, fmt.Errorf("no sheets found in XLSX file")
	}

	sheetName := sheets[0]
	rows, err := f.GetRows(sheetName)
	if err != nil {
		return nil, fmt.Errorf("reading rows: %w", err)
	}

	if len(rows) < 2 {
		return nil, fmt.Errorf("not enough rows (need header + data)")
	}

	// First row is headers
	headers := rows[0]

	// Parse data rows
	tableData := &TableData{
		Headers: headers,
		Rows:    make([]map[string]string, 0),
		Source:  filePath,
	}

	for i := 1; i < len(rows); i++ {
		row := rows[i]
		rowData := make(map[string]string)

		for j, header := range headers {
			if j < len(row) {
				rowData[header] = row[j]
			} else {
				rowData[header] = ""
			}
		}

		tableData.Rows = append(tableData.Rows, rowData)
	}

	return tableData, nil
}
