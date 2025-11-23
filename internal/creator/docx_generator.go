package creator

import (
	"fmt"
	"strings"
)

// GenerateDOCX creates a simple text file with table data
// TODO: Replace with proper DOCX generation using appropriate library
func GenerateDOCX(outputPath string, schema TableSchema, rowCount int) error {
	// Change extension to .txt for now
	outputPath = strings.Replace(outputPath, ".docx", ".txt", 1)

	var content strings.Builder

	// Add title
	title := getSchemaTitle(schema)
	content.WriteString(title + "\n")
	content.WriteString(strings.Repeat("=", len(title)) + "\n\n")

	// Generate table based on schema
	switch schema {
	case Schema1:
		generateSchema1Text(&content, rowCount)
	case Schema2:
		generateSchema2Text(&content, rowCount)
	case Schema3:
		generateSchema3Text(&content, rowCount)
	}

	// Write to file
	return writeTextFile(outputPath, content.String())
}

func getSchemaTitle(schema TableSchema) string {
	titles := map[TableSchema]string{
		Schema1: "Реєстр мешканців",
		Schema2: "Повна інформація про мешканців",
		Schema3: "Реєстр інвалідності",
	}
	return titles[schema]
}

func generateSchema1Text(content *strings.Builder, rowCount int) {
	// Headers: ПІБ | Квартира | Номер телефону
	content.WriteString(fmt.Sprintf("%-40s | %-10s | %-20s\n", "ПІБ", "Квартира", "Номер телефону"))
	content.WriteString(strings.Repeat("-", 75) + "\n")

	for row := 0; row < rowCount; row++ {
		person := GeneratePersonData()
		content.WriteString(fmt.Sprintf("%-40s | %-10s | %-20s\n",
			person.FullName, person.Apartment, person.Phone))
	}
}

func generateSchema2Text(content *strings.Builder, rowCount int) {
	// Headers: Ім'я | По батькові | Прізвище | Паспорт | Ідентифікаційний | Телефон
	content.WriteString(fmt.Sprintf("%-15s | %-15s | %-15s | %-12s | %-15s | %-20s\n",
		"Ім'я", "По батькові", "Прізвище", "Паспорт", "Ідентифікаційний", "Телефон"))
	content.WriteString(strings.Repeat("-", 110) + "\n")

	for row := 0; row < rowCount; row++ {
		person := GeneratePersonData()
		content.WriteString(fmt.Sprintf("%-15s | %-15s | %-15s | %-12s | %-15s | %-20s\n",
			person.FirstName, person.Patronymic, person.LastName,
			person.Passport, person.TaxID, person.Phone))
	}
}

func generateSchema3Text(content *strings.Builder, rowCount int) {
	// Headers: Прізвище | Ідентифікаційний номер | Інвалідність | Квартира
	content.WriteString(fmt.Sprintf("%-20s | %-25s | %-20s | %-10s\n",
		"Прізвище", "Ідентифікаційний номер", "Інвалідність", "Квартира"))
	content.WriteString(strings.Repeat("-", 80) + "\n")

	for row := 0; row < rowCount; row++ {
		person := GeneratePersonData()
		content.WriteString(fmt.Sprintf("%-20s | %-25s | %-20s | %-10s\n",
			person.LastName, person.TaxID, person.Disability, person.Apartment))
	}
}

func writeTextFile(path, content string) error {
	// Using existing file writing function
	return writeToFile(path, []byte(content))
}
