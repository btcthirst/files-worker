package mixer

// TableData represents parsed table data from a document
type TableData struct {
	Headers []string            // Column headers
	Rows    []map[string]string // Each row is a map of column->value
	Source  string              // Source file path
}

// DocumentParser is an interface for parsing different document types
type DocumentParser interface {
	Parse(filePath string) (*TableData, error)
	Supports(filePath string) bool
}

// PersonData represents normalized personal data
type PersonData struct {
	FullName    string            // ПІБ
	FirstName   string            // Ім'я
	LastName    string            // Прізвище
	Patronymic  string            // По батькові
	Phone       string            // Телефон
	Passport    string            // Паспорт
	TaxID       string            // Ідентифікаційний номер
	Apartment   string            // Квартира
	Disability  string            // Інвалідність
	Source      string            // Source file
	ExtraFields map[string]string // Any other fields
}
