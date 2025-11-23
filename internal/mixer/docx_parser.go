package mixer

import (
	"archive/zip"
	"encoding/xml"
	"fmt"
	"io"
	"path/filepath"
	"strings"
)

// DOCXParser parses DOCX files by extracting XML
type DOCXParser struct{}

// NewDOCXParser creates a new DOCX parser
func NewDOCXParser() *DOCXParser {
	return &DOCXParser{}
}

// Supports checks if file is DOCX
func (p *DOCXParser) Supports(filePath string) bool {
	return strings.ToLower(filepath.Ext(filePath)) == ".docx"
}

// Parse extracts table data from DOCX file
func (p *DOCXParser) Parse(filePath string) (*TableData, error) {
	// Open DOCX as ZIP
	r, err := zip.OpenReader(filePath)
	if err != nil {
		return nil, fmt.Errorf("opening DOCX as ZIP: %w", err)
	}
	defer r.Close()

	// Find document.xml
	var documentXML io.ReadCloser
	for _, f := range r.File {
		if f.Name == "word/document.xml" {
			documentXML, err = f.Open()
			if err != nil {
				return nil, fmt.Errorf("opening document.xml: %w", err)
			}
			defer documentXML.Close()
			break
		}
	}

	if documentXML == nil {
		return nil, fmt.Errorf("document.xml not found in DOCX")
	}

	// Parse XML
	var doc WordDocument
	decoder := xml.NewDecoder(documentXML)
	if err := decoder.Decode(&doc); err != nil {
		return nil, fmt.Errorf("parsing document.xml: %w", err)
	}

	// Extract first table
	if len(doc.Body.Tables) == 0 {
		return nil, fmt.Errorf("no tables found in document")
	}

	table := doc.Body.Tables[0]
	if len(table.Rows) < 2 {
		return nil, fmt.Errorf("table has less than 2 rows")
	}

	// Extract headers
	headers := make([]string, 0)
	for _, cell := range table.Rows[0].Cells {
		text := extractText(cell.Paragraphs)
		headers = append(headers, strings.TrimSpace(text))
	}

	if len(headers) == 0 {
		return nil, fmt.Errorf("no headers found")
	}

	// Extract data rows
	tableData := &TableData{
		Headers: headers,
		Rows:    make([]map[string]string, 0),
		Source:  filePath,
	}

	for i := 1; i < len(table.Rows); i++ {
		row := table.Rows[i]
		rowData := make(map[string]string)

		for j, cell := range row.Cells {
			var header string
			if j < len(headers) {
				header = headers[j]
			} else {
				header = fmt.Sprintf("Column%d", j+1)
			}

			text := extractText(cell.Paragraphs)
			rowData[header] = strings.TrimSpace(text)
		}

		tableData.Rows = append(tableData.Rows, rowData)
	}

	return tableData, nil
}

// extractText extracts text from paragraphs
func extractText(paragraphs []Paragraph) string {
	var result strings.Builder
	for _, para := range paragraphs {
		for _, run := range para.Runs {
			result.WriteString(run.Text)
			result.WriteString(" ")
		}
	}
	return strings.TrimSpace(result.String())
}

// XML structures for DOCX
type WordDocument struct {
	XMLName xml.Name `xml:"document"`
	Body    Body     `xml:"body"`
}

type Body struct {
	Tables []Table `xml:"tbl"`
}

type Table struct {
	Rows []Row `xml:"tr"`
}

type Row struct {
	Cells []Cell `xml:"tc"`
}

type Cell struct {
	Paragraphs []Paragraph `xml:"p"`
}

type Paragraph struct {
	Runs []Run `xml:"r"`
}

type Run struct {
	Text string `xml:"t"`
}
