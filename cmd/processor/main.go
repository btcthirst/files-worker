package main

import (
	"archive/zip"
	"encoding/xml"
	"fmt"
	"io/ioutil"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/xuri/excelize/v2"
)

// Data structures
type Record map[string]string // Column Name -> Value

// Global storage
// Key: PIB (normalized)
// Value: Map of Column -> Set of Values
var globalData = make(map[string]map[string]map[string]bool)
var allColumns = make(map[string]bool)

func main() {
	root := "workdir" // Or "." if running from inside
	if len(os.Args) > 1 {
		root = os.Args[1]
	}

	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}

		ext := strings.ToLower(filepath.Ext(path))
		if ext == ".xlsx" {
			fmt.Printf("Processing XLSX: %s\n", path)
			if err := processXLSX(path); err != nil {
				log.Printf("Error processing XLSX %s: %v", path, err)
			}
		} else if ext == ".docx" {
			fmt.Printf("Processing DOCX: %s\n", path)
			if err := processDOCX(path); err != nil {
				log.Printf("Error processing DOCX %s: %v", path, err)
			}
		}
		return nil
	})

	if err != nil {
		log.Fatalf("Error walking directory: %v", err)
	}

	if err := generateSummary("summary_merged.xlsx"); err != nil {
		log.Fatalf("Failed to generate summary: %v", err)
	}
	fmt.Println("Done. Created summary_merged.xlsx")
}

func processXLSX(path string) error {
	f, err := excelize.OpenFile(path)
	if err != nil {
		return err
	}
	defer f.Close()

	// Assume data is in the first sheet
	sheetName := f.GetSheetName(0)
	rows, err := f.GetRows(sheetName)
	if err != nil {
		return err
	}

	if len(rows) < 2 {
		return nil // No data
	}

	headers := rows[0]
	for _, row := range rows[1:] {
		record := make(Record)
		for i, cell := range row {
			if i < len(headers) {
				record[headers[i]] = cell
			}
		}
		mergeRecord(record)
	}
	return nil
}

// DOCX XML Structures
type WordDocument struct {
	Body Body `xml:"body"`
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

func (c Cell) Text() string {
	var sb strings.Builder
	for _, p := range c.Paragraphs {
		for _, r := range p.Runs {
			sb.WriteString(r.Text)
		}
	}
	return sb.String()
}

func processDOCX(path string) error {
	r, err := zip.OpenReader(path)
	if err != nil {
		return err
	}
	defer r.Close()

	var docXML []byte
	for _, f := range r.File {
		if f.Name == "word/document.xml" {
			rc, err := f.Open()
			if err != nil {
				return err
			}
			docXML, err = ioutil.ReadAll(rc)
			rc.Close()
			if err != nil {
				return err
			}
			break
		}
	}

	if docXML == nil {
		return fmt.Errorf("word/document.xml not found")
	}

	var doc WordDocument
	if err := xml.Unmarshal(docXML, &doc); err != nil {
		return err
	}

	for _, tbl := range doc.Body.Tables {
		if len(tbl.Rows) < 2 {
			continue
		}

		// Extract headers
		var headers []string
		for _, cell := range tbl.Rows[0].Cells {
			headers = append(headers, cell.Text())
		}

		// Extract rows
		for _, row := range tbl.Rows[1:] {
			record := make(Record)
			for i, cell := range row.Cells {
				if i < len(headers) {
					record[headers[i]] = cell.Text()
				}
			}
			mergeRecord(record)
		}
	}

	return nil
}

func mergeRecord(r Record) {
	// Identify PIB
	pib := ""
	// Try specific columns
	if v, ok := r["ПІБ"]; ok {
		pib = v
	} else if v, ok := r["Full Name"]; ok {
		pib = v
	} else {
		// Try composite
		l := r["Прізвище"]
		f := r["Ім'я"]
		p := r["Побатькові"]
		if l != "" && f != "" {
			pib = strings.TrimSpace(fmt.Sprintf("%s %s %s", l, f, p))
		}
	}

	if pib == "" {
		return // Skip if no identifier
	}

	// Normalize PIB
	pib = strings.TrimSpace(pib)

	if _, ok := globalData[pib]; !ok {
		globalData[pib] = make(map[string]map[string]bool)
	}

	for k, v := range r {
		v = strings.TrimSpace(v)
		if v == "" {
			continue
		}

		allColumns[k] = true

		if _, ok := globalData[pib][k]; !ok {
			globalData[pib][k] = make(map[string]bool)
		}
		globalData[pib][k][v] = true
	}
}

func generateSummary(filename string) error {
	f := excelize.NewFile()
	defer f.Close()

	sheet := "Sheet1"
	index, err := f.NewSheet(sheet)
	if err != nil {
		return err
	}
	f.SetActiveSheet(index)

	// Sort columns
	var cols []string
	// Ensure specific order if possible: No, PIB, Phone, Passport, INN
	priority := []string{"No", "ПІБ", "Телефон", "Паспорт", "INN"}
	seen := make(map[string]bool)

	for _, c := range priority {
		if allColumns[c] {
			cols = append(cols, c)
			seen[c] = true
		}
	}

	var otherCols []string
	for c := range allColumns {
		if !seen[c] {
			otherCols = append(otherCols, c)
		}
	}
	sort.Strings(otherCols)
	cols = append(cols, otherCols...)

	// Write headers
	for i, c := range cols {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue(sheet, cell, c)
	}

	// Write data
	rowIdx := 2
	for _, data := range globalData {
		for colIdx, colName := range cols {
			cell, _ := excelize.CoordinatesToCellName(colIdx+1, rowIdx)

			valuesMap := data[colName]
			var values []string
			for v := range valuesMap {
				values = append(values, v)
			}
			sort.Strings(values)

			val := strings.Join(values, "/")
			f.SetCellValue(sheet, cell, val)
		}
		rowIdx++
	}

	return f.SaveAs(filename)
}
