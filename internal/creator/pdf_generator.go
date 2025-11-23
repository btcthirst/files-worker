package creator

import (
	"fmt"

	"github.com/jung-kurt/gofpdf"
)

// GeneratePDF creates a PDF file with the specified schema
func GeneratePDF(outputPath string, schema TableSchema, rowCount int) error {
	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.AddPage()

	// Add UTF-8 font support for Ukrainian
	// Using built-in Helvetica for simplicity, as custom fonts require font files
	pdf.SetFont("Helvetica", "", 12)

	// Add title
	title := getSchemaTitle(schema)
	pdf.SetFont("Helvetica", "B", 14)
	pdf.CellFormat(190, 10, convertToCP1251(title), "", 1, "C", false, 0, "")
	pdf.Ln(5)

	pdf.SetFont("Helvetica", "", 10)

	// Generate table based on schema
	switch schema {
	case Schema1:
		generateSchema1PDF(pdf, rowCount)
	case Schema2:
		generateSchema2PDF(pdf, rowCount)
	case Schema3:
		generateSchema3PDF(pdf, rowCount)
	}

	// Save the PDF
	if err := pdf.OutputFileAndClose(outputPath); err != nil {
		return fmt.Errorf("saving PDF file: %w", err)
	}

	return nil
}

func generateSchema1PDF(pdf *gofpdf.Fpdf, rowCount int) {
	// Headers: ПІБ | Квартира | Номер телефону
	headers := []string{"PIB", "Kv.", "Telefon"}
	widths := []float64{100, 30, 60}

	// Draw header row
	pdf.SetFont("Helvetica", "B", 10)
	pdf.SetFillColor(224, 224, 224)
	for i, header := range headers {
		pdf.CellFormat(widths[i], 7, header, "1", 0, "C", true, 0, "")
	}
	pdf.Ln(-1)

	// Draw data rows
	pdf.SetFont("Helvetica", "", 9)
	for row := 0; row < rowCount; row++ {
		person := GeneratePersonData()

		// Transliterate Ukrainian to Latin for PDF compatibility
		pdf.CellFormat(widths[0], 7, transliterate(person.FullName), "1", 0, "L", false, 0, "")
		pdf.CellFormat(widths[1], 7, person.Apartment, "1", 0, "C", false, 0, "")
		pdf.CellFormat(widths[2], 7, person.Phone, "1", 0, "L", false, 0, "")
		pdf.Ln(-1)
	}
}

func generateSchema2PDF(pdf *gofpdf.Fpdf, rowCount int) {
	// Headers: Ім'я | По батькові | Прізвище | Паспорт | ID | Телефон
	headers := []string{"Imya", "Po bat.", "Prizvyshche", "Pasport", "ID", "Tel"}
	widths := []float64{30, 30, 30, 25, 30, 45}

	// Draw header row
	pdf.SetFont("Helvetica", "B", 9)
	pdf.SetFillColor(224, 224, 224)
	for i, header := range headers {
		pdf.CellFormat(widths[i], 7, header, "1", 0, "C", true, 0, "")
	}
	pdf.Ln(-1)

	// Draw data rows
	pdf.SetFont("Helvetica", "", 8)
	for row := 0; row < rowCount; row++ {
		person := GeneratePersonData()

		pdf.CellFormat(widths[0], 7, transliterate(person.FirstName), "1", 0, "L", false, 0, "")
		pdf.CellFormat(widths[1], 7, transliterate(person.Patronymic), "1", 0, "L", false, 0, "")
		pdf.CellFormat(widths[2], 7, transliterate(person.LastName), "1", 0, "L", false, 0, "")
		pdf.CellFormat(widths[3], 7, transliterate(person.Passport), "1", 0, "C", false, 0, "")
		pdf.CellFormat(widths[4], 7, person.TaxID, "1", 0, "C", false, 0, "")
		pdf.CellFormat(widths[5], 7, person.Phone, "1", 0, "L", false, 0, "")
		pdf.Ln(-1)
	}
}

func generateSchema3PDF(pdf *gofpdf.Fpdf, rowCount int) {
	// Headers: Прізвище | ID номер | Інвалідність | Квартира
	headers := []string{"Prizvyshche", "ID nomer", "Invalidnist", "Kv."}
	widths := []float64{50, 50, 50, 40}

	// Draw header row
	pdf.SetFont("Helvetica", "B", 10)
	pdf.SetFillColor(224, 224, 224)
	for i, header := range headers {
		pdf.CellFormat(widths[i], 7, header, "1", 0, "C", true, 0, "")
	}
	pdf.Ln(-1)

	// Draw data rows
	pdf.SetFont("Helvetica", "", 9)
	for row := 0; row < rowCount; row++ {
		person := GeneratePersonData()

		pdf.CellFormat(widths[0], 7, transliterate(person.LastName), "1", 0, "L", false, 0, "")
		pdf.CellFormat(widths[1], 7, person.TaxID, "1", 0, "C", false, 0, "")
		pdf.CellFormat(widths[2], 7, transliterate(person.Disability), "1", 0, "L", false, 0, "")
		pdf.CellFormat(widths[3], 7, person.Apartment, "1", 0, "C", false, 0, "")
		pdf.Ln(-1)
	}
}

// transliterate converts Ukrainian Cyrillic to Latin characters
func transliterate(text string) string {
	translitMap := map[rune]string{
		'А': "A", 'а': "a", 'Б': "B", 'б': "b", 'В': "V", 'в': "v",
		'Г': "H", 'г': "h", 'Ґ': "G", 'ґ': "g", 'Д': "D", 'д': "d",
		'Е': "E", 'е': "e", 'Є': "Ye", 'є': "ie", 'Ж': "Zh", 'ж': "zh",
		'З': "Z", 'з': "z", 'И': "Y", 'и': "y", 'І': "I", 'і': "i",
		'Ї': "Yi", 'ї': "i", 'Й': "Y", 'й': "i", 'К': "K", 'к': "k",
		'Л': "L", 'л': "l", 'М': "M", 'м': "m", 'Н': "N", 'н': "n",
		'О': "O", 'о': "o", 'П': "P", 'п': "p", 'Р': "R", 'р': "r",
		'С': "S", 'с': "s", 'Т': "T", 'т': "t", 'У': "U", 'у': "u",
		'Ф': "F", 'ф': "f", 'Х': "Kh", 'х': "kh", 'Ц': "Ts", 'ц': "ts",
		'Ч': "Ch", 'ч': "ch", 'Ш': "Sh", 'ш': "sh", 'Щ': "Shch", 'щ': "shch",
		'Ь': "", 'ь': "", 'Ю': "Yu", 'ю': "iu", 'Я': "Ya", 'я': "ia",
		'\'': "", '\u2019': "",
	}

	result := ""
	for _, char := range text {
		if trans, ok := translitMap[char]; ok {
			result += trans
		} else {
			result += string(char)
		}
	}
	return result
}

// convertToCP1251 is a placeholder for title conversion
func convertToCP1251(text string) string {
	// For simplicity, using transliteration for titles as well
	return transliterate(text)
}
