package creator

import (
	"fmt"
	"path/filepath"

	"github.com/xuri/excelize/v2"
)

// TableSchema defines different table formats
type TableSchema int

const (
	Schema1 TableSchema = iota // ПІБ | Квартира | Номер телефону
	Schema2                    // Ім'я | По батькові | Прізвище | Паспорт | Ідентифікаційний | Телефон
	Schema3                    // Прізвище | Ідентифікаційний номер | Інвалідність | Квартира
)

// GenerateXLSX creates an Excel file with the specified schema
func GenerateXLSX(outputPath string, schema TableSchema, rowCount int) error {
	f := excelize.NewFile()
	defer f.Close()

	sheetName := "Sheet1"

	// Set headers and data based on schema
	switch schema {
	case Schema1:
		if err := generateSchema1XLSX(f, sheetName, rowCount); err != nil {
			return err
		}
	case Schema2:
		if err := generateSchema2XLSX(f, sheetName, rowCount); err != nil {
			return err
		}
	case Schema3:
		if err := generateSchema3XLSX(f, sheetName, rowCount); err != nil {
			return err
		}
	}

	// Save the file
	if err := f.SaveAs(outputPath); err != nil {
		return fmt.Errorf("saving XLSX file: %w", err)
	}

	return nil
}

func generateSchema1XLSX(f *excelize.File, sheetName string, rowCount int) error {
	// Headers: ПІБ | Квартира | Номер телефону
	headers := []string{"ПІБ", "Квартира", "Номер телефону"}

	// Set header style
	style, _ := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true},
		Fill: excelize.Fill{Type: "pattern", Color: []string{"#E0E0E0"}, Pattern: 1},
		Border: []excelize.Border{
			{Type: "left", Color: "000000", Style: 1},
			{Type: "top", Color: "000000", Style: 1},
			{Type: "bottom", Color: "000000", Style: 1},
			{Type: "right", Color: "000000", Style: 1},
		},
	})

	// Write headers
	for i, header := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue(sheetName, cell, header)
		f.SetCellStyle(sheetName, cell, cell, style)
	}

	// Generate data rows
	for row := 2; row <= rowCount+1; row++ {
		person := GeneratePersonData()
		f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), person.FullName)
		f.SetCellValue(sheetName, fmt.Sprintf("B%d", row), person.Apartment)
		f.SetCellValue(sheetName, fmt.Sprintf("C%d", row), person.Phone)
	}

	// Set column widths
	f.SetColWidth(sheetName, "A", "A", 35)
	f.SetColWidth(sheetName, "B", "B", 12)
	f.SetColWidth(sheetName, "C", "C", 18)

	return nil
}

func generateSchema2XLSX(f *excelize.File, sheetName string, rowCount int) error {
	// Headers: Ім'я | По батькові | Прізвище | Паспорт | Ідентифікаційний | Телефон
	headers := []string{"Ім'я", "По батькові", "Прізвище", "Паспорт", "Ідентифікаційний", "Телефон"}

	style, _ := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true},
		Fill: excelize.Fill{Type: "pattern", Color: []string{"#E0E0E0"}, Pattern: 1},
		Border: []excelize.Border{
			{Type: "left", Color: "000000", Style: 1},
			{Type: "top", Color: "000000", Style: 1},
			{Type: "bottom", Color: "000000", Style: 1},
			{Type: "right", Color: "000000", Style: 1},
		},
	})

	// Write headers
	for i, header := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue(sheetName, cell, header)
		f.SetCellStyle(sheetName, cell, cell, style)
	}

	// Generate data rows
	for row := 2; row <= rowCount+1; row++ {
		person := GeneratePersonData()
		f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), person.FirstName)
		f.SetCellValue(sheetName, fmt.Sprintf("B%d", row), person.Patronymic)
		f.SetCellValue(sheetName, fmt.Sprintf("C%d", row), person.LastName)
		f.SetCellValue(sheetName, fmt.Sprintf("D%d", row), person.Passport)
		f.SetCellValue(sheetName, fmt.Sprintf("E%d", row), person.TaxID)
		f.SetCellValue(sheetName, fmt.Sprintf("F%d", row), person.Phone)
	}

	// Set column widths
	f.SetColWidth(sheetName, "A", "C", 15)
	f.SetColWidth(sheetName, "D", "D", 12)
	f.SetColWidth(sheetName, "E", "E", 15)
	f.SetColWidth(sheetName, "F", "F", 18)

	return nil
}

func generateSchema3XLSX(f *excelize.File, sheetName string, rowCount int) error {
	// Headers: Прізвище | Ідентифікаційний номер | Інвалідність | Квартира
	headers := []string{"Прізвище", "Ідентифікаційний номер", "Інвалідність", "Квартира"}

	style, _ := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true},
		Fill: excelize.Fill{Type: "pattern", Color: []string{"#E0E0E0"}, Pattern: 1},
		Border: []excelize.Border{
			{Type: "left", Color: "000000", Style: 1},
			{Type: "top", Color: "000000", Style: 1},
			{Type: "bottom", Color: "000000", Style: 1},
			{Type: "right", Color: "000000", Style: 1},
		},
	})

	// Write headers
	for i, header := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue(sheetName, cell, header)
		f.SetCellStyle(sheetName, cell, cell, style)
	}

	// Generate data rows
	for row := 2; row <= rowCount+1; row++ {
		person := GeneratePersonData()
		f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), person.LastName)
		f.SetCellValue(sheetName, fmt.Sprintf("B%d", row), person.TaxID)
		f.SetCellValue(sheetName, fmt.Sprintf("C%d", row), person.Disability)
		f.SetCellValue(sheetName, fmt.Sprintf("D%d", row), person.Apartment)
	}

	// Set column widths
	f.SetColWidth(sheetName, "A", "A", 18)
	f.SetColWidth(sheetName, "B", "B", 20)
	f.SetColWidth(sheetName, "C", "C", 18)
	f.SetColWidth(sheetName, "D", "D", 12)

	return nil
}

// GetSchemaByIndex returns a schema based on index (cycles through available schemas)
func GetSchemaByIndex(index int) TableSchema {
	schemas := []TableSchema{Schema1, Schema2, Schema3}
	return schemas[index%len(schemas)]
}

// GetSchemaName returns a human-readable name for the schema
func GetSchemaName(schema TableSchema) string {
	names := map[TableSchema]string{
		Schema1: "ПІБ_Квартира_Телефон",
		Schema2: "Повні_дані",
		Schema3: "Інвалідність",
	}
	return names[schema]
}

// GetOutputFileName generates a filename for a document
func GetOutputFileName(dir, docType string, index int, schema TableSchema) string {
	schemaName := GetSchemaName(schema)
	return filepath.Join(dir, fmt.Sprintf("%s_%d_%s.%s", docType, index+1, schemaName, docType))
}
