package mixer

import (
	"fmt"
	"strings"

	"github.com/xuri/excelize/v2"
)

// Merger merges data from multiple sources with deduplication
type Merger struct {
	records map[string]*PersonData // Key is FullName
}

// NewMerger creates a new merger
func NewMerger() *Merger {
	return &Merger{
		records: make(map[string]*PersonData),
	}
}

// Add adds a person record, merging with existing if FullName matches
func (m *Merger) Add(person *PersonData) {
	if person.FullName == "" {
		return // Skip records without FullName
	}

	// Normalize FullName for matching
	key := normalizeFullName(person.FullName)

	existing, exists := m.records[key]
	if !exists {
		// New record
		m.records[key] = person
		return
	}

	// Merge with existing record
	m.mergeRecords(existing, person)
}

// mergeRecords merges fields from source into target (non-empty values only)
func (m *Merger) mergeRecords(target, source *PersonData) {
	if source.FirstName != "" && target.FirstName == "" {
		target.FirstName = source.FirstName
	}
	if source.LastName != "" && target.LastName == "" {
		target.LastName = source.LastName
	}
	if source.Patronymic != "" && target.Patronymic == "" {
		target.Patronymic = source.Patronymic
	}
	if source.Phone != "" && target.Phone == "" {
		target.Phone = source.Phone
	}
	if source.Passport != "" && target.Passport == "" {
		target.Passport = source.Passport
	}
	if source.TaxID != "" && target.TaxID == "" {
		target.TaxID = source.TaxID
	}
	if source.Apartment != "" && target.Apartment == "" {
		target.Apartment = source.Apartment
	}
	if source.Disability != "" && target.Disability == "" {
		target.Disability = source.Disability
	}

	// Merge extra fields
	for key, value := range source.ExtraFields {
		if _, exists := target.ExtraFields[key]; !exists && value != "" {
			target.ExtraFields[key] = value
		}
	}

	// Append source to sources list
	if !strings.Contains(target.Source, source.Source) {
		target.Source = target.Source + "; " + source.Source
	}
}

// GetRecords returns all merged records
func (m *Merger) GetRecords() []*PersonData {
	records := make([]*PersonData, 0, len(m.records))
	for _, record := range m.records {
		records = append(records, record)
	}
	return records
}

// WriteToXLSX writes merged data to XLSX file
func (m *Merger) WriteToXLSX(outputPath string) error {
	f := excelize.NewFile()
	defer f.Close()

	sheetName := "Merged Data"
	index, err := f.NewSheet(sheetName)
	if err != nil {
		return fmt.Errorf("creating sheet: %w", err)
	}
	f.SetActiveSheet(index)
	f.DeleteSheet("Sheet1") // Remove default sheet

	// Build column list
	columns := []string{
		"ПІБ",
		"Ім'я",
		"Прізвище",
		"По батькові",
		"Телефон",
		"Паспорт",
		"Ідентифікаційний номер",
		"Квартира",
		"Інвалідність",
	}

	// Add extra field columns from all records
	extraColumns := make(map[string]bool)
	for _, record := range m.records {
		for key := range record.ExtraFields {
			if !extraColumns[key] {
				extraColumns[key] = true
				columns = append(columns, key)
			}
		}
	}

	// Write headers with styling
	headerStyle, _ := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true},
		Fill: excelize.Fill{Type: "pattern", Color: []string{"#E0E0E0"}, Pattern: 1},
		Border: []excelize.Border{
			{Type: "left", Color: "000000", Style: 1},
			{Type: "top", Color: "000000", Style: 1},
			{Type: "bottom", Color: "000000", Style: 1},
			{Type: "right", Color: "000000", Style: 1},
		},
	})

	for i, col := range columns {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue(sheetName, cell, col)
		f.SetCellStyle(sheetName, cell, cell, headerStyle)
	}

	// Write data rows
	row := 2
	for _, record := range m.records {
		f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), record.FullName)
		f.SetCellValue(sheetName, fmt.Sprintf("B%d", row), record.FirstName)
		f.SetCellValue(sheetName, fmt.Sprintf("C%d", row), record.LastName)
		f.SetCellValue(sheetName, fmt.Sprintf("D%d", row), record.Patronymic)
		f.SetCellValue(sheetName, fmt.Sprintf("E%d", row), record.Phone)
		f.SetCellValue(sheetName, fmt.Sprintf("F%d", row), record.Passport)
		f.SetCellValue(sheetName, fmt.Sprintf("G%d", row), record.TaxID)
		f.SetCellValue(sheetName, fmt.Sprintf("H%d", row), record.Apartment)
		f.SetCellValue(sheetName, fmt.Sprintf("I%d", row), record.Disability)

		// Write extra fields
		col := 10
		for _, colName := range columns[9:] {
			cell, _ := excelize.CoordinatesToCellName(col, row)
			if value, exists := record.ExtraFields[colName]; exists {
				f.SetCellValue(sheetName, cell, value)
			}
			col++
		}

		row++
	}

	// Auto-fit columns
	for i := range columns {
		colName, _ := excelize.ColumnNumberToName(i + 1)
		f.SetColWidth(sheetName, colName, colName, 20)
	}

	return f.SaveAs(outputPath)
}

// normalizeFullName normalizes a full name for comparison
func normalizeFullName(name string) string {
	// Convert to lowercase and trim spaces
	normalized := strings.ToLower(strings.TrimSpace(name))
	// Remove extra spaces
	normalized = strings.Join(strings.Fields(normalized), " ")
	return normalized
}
