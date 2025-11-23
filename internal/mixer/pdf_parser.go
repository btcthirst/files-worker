package mixer

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/ledongthuc/pdf"
)

// PDFParser parses PDF files
type PDFParser struct{}

// NewPDFParser creates a new PDF parser
func NewPDFParser() *PDFParser {
	return &PDFParser{}
}

// Supports checks if file is PDF
func (p *PDFParser) Supports(filePath string) bool {
	return strings.ToLower(filepath.Ext(filePath)) == ".pdf"
}

// Parse extracts table data from PDF file
func (p *PDFParser) Parse(filePath string) (*TableData, error) {
	// Open PDF file
	f, r, err := pdf.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("opening PDF: %w", err)
	}
	defer f.Close()

	// Extract text from all pages
	var allText strings.Builder
	numPages := r.NumPage()

	for pageNum := 1; pageNum <= numPages; pageNum++ {
		page := r.Page(pageNum)
		if page.V.IsNull() {
			continue
		}

		text, err := page.GetPlainText(nil)
		if err != nil {
			continue // Skip pages with extraction errors
		}

		allText.WriteString(text)
		allText.WriteString("\n")
	}

	fullText := allText.String()
	if strings.TrimSpace(fullText) == "" {
		return nil, fmt.Errorf("no text content found in PDF")
	}

	// Try to parse as table
	return p.parseTextAsTable(fullText, filePath)
}

// parseTextAsTable attempts to parse extracted text as a table
func (p *PDFParser) parseTextAsTable(text string, source string) (*TableData, error) {
	lines := strings.Split(text, "\n")

	// Filter out empty lines and find table-like structures
	var tableLines []string
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed != "" && !isSeparatorLine(trimmed) {
			tableLines = append(tableLines, line)
		}
	}

	if len(tableLines) < 2 {
		return nil, fmt.Errorf("not enough data for table (need at least 2 lines)")
	}

	// Try to detect delimiter and parse
	// First, try to find a header line with known column names
	headerIdx := -1
	for i, line := range tableLines {
		if containsTableHeaders(line) {
			headerIdx = i
			break
		}
	}

	if headerIdx == -1 {
		// No clear header found, assume first line is header
		headerIdx = 0
	}

	headerLine := tableLines[headerIdx]
	headers := parseTableRow(headerLine)

	if len(headers) == 0 {
		return nil, fmt.Errorf("could not parse headers from line: %s", headerLine)
	}

	// Parse data rows
	tableData := &TableData{
		Headers: headers,
		Rows:    make([]map[string]string, 0),
		Source:  source,
	}

	for i := headerIdx + 1; i < len(tableLines); i++ {
		values := parseTableRow(tableLines[i])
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

	if len(tableData.Rows) == 0 {
		return nil, fmt.Errorf("no data rows found")
	}

	return tableData, nil
}

// containsTableHeaders checks if line contains known table header keywords
func containsTableHeaders(line string) bool {
	lowerLine := strings.ToLower(line)

	keywords := []string{
		"піб", "ім'я", "прізвище", "телефон", "паспорт",
		"pib", "imya", "prizvyshche", "telefon", "pasport",
		"phone", "passport", "name", "surname",
		"ідентифікаційний", "квартира", "інвалідність",
	}

	matchCount := 0
	for _, keyword := range keywords {
		if strings.Contains(lowerLine, keyword) {
			matchCount++
		}
	}

	// If we find at least 2 keywords, likely a header
	return matchCount >= 2
}
