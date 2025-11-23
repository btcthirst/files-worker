package mixer

import (
	"strings"
)

// Analyzer analyzes table data and identifies personal data columns
type Analyzer struct {
	columnMappings map[string]string // Maps various column names to canonical names
}

// NewAnalyzer creates a new analyzer
func NewAnalyzer() *Analyzer {
	return &Analyzer{
		columnMappings: buildColumnMappings(),
	}
}

// NormalizeTableData converts TableData to PersonData records
func (a *Analyzer) NormalizeTableData(table *TableData) []*PersonData {
	records := make([]*PersonData, 0)

	for _, row := range table.Rows {
		person := &PersonData{
			Source:      table.Source,
			ExtraFields: make(map[string]string),
		}

		for header, value := range row {
			canonicalField := a.normalizeColumnName(header)
			value = strings.TrimSpace(value)

			switch canonicalField {
			case "піб", "fullname":
				person.FullName = value
			case "ім'я", "firstname":
				person.FirstName = value
			case "прізвище", "lastname":
				person.LastName = value
			case "по батькові", "patronymic":
				person.Patronymic = value
			case "телефон", "phone":
				person.Phone = value
			case "паспорт", "passport":
				person.Passport = value
			case "ідентифікаційний", "taxid", "id":
				person.TaxID = value
			case "квартира", "apartment":
				person.Apartment = value
			case "інвалідність", "disability":
				person.Disability = value
			default:
				if value != "" {
					person.ExtraFields[header] = value
				}
			}
		}

		// If FullName is empty but we have components, build it
		if person.FullName == "" && person.FirstName != "" {
			parts := make([]string, 0)
			if person.LastName != "" {
				parts = append(parts, person.LastName)
			}
			if person.FirstName != "" {
				parts = append(parts, person.FirstName)
			}
			if person.Patronymic != "" {
				parts = append(parts, person.Patronymic)
			}
			person.FullName = strings.Join(parts, " ")
		}

		records = append(records, person)
	}

	return records
}

// normalizeColumnName maps column name to canonical field name
func (a *Analyzer) normalizeColumnName(name string) string {
	normalized := strings.ToLower(strings.TrimSpace(name))

	if canonical, ok := a.columnMappings[normalized]; ok {
		return canonical
	}

	return normalized
}

// buildColumnMappings creates mapping of various column names to canonical names
func buildColumnMappings() map[string]string {
	mappings := make(map[string]string)

	// ПІБ variations
	mappings["піб"] = "піб"
	mappings["п.і.б."] = "піб"
	mappings["п.і.б"] = "піб"
	mappings["повне ім'я"] = "піб"
	mappings["fullname"] = "fullname"
	mappings["full name"] = "fullname"
	mappings["pib"] = "піб"

	// First name
	mappings["ім'я"] = "ім'я"
	mappings["імя"] = "ім'я"
	mappings["firstname"] = "firstname"
	mappings["first name"] = "firstname"
	mappings["imya"] = "ім'я"

	// Last name
	mappings["прізвище"] = "прізвище"
	mappings["призвище"] = "прізвище"
	mappings["lastname"] = "lastname"
	mappings["last name"] = "lastname"
	mappings["prizvyshche"] = "прізвище"

	// Patronymic
	mappings["по батькові"] = "по батькові"
	mappings["по-батькові"] = "по батькові"
	mappings["побатькові"] = "по батькові"
	mappings["patronymic"] = "patronymic"
	mappings["po bat."] = "по батькові"

	// Phone
	mappings["телефон"] = "телефон"
	mappings["номер телефону"] = "телефон"
	mappings["phone"] = "phone"
	mappings["telefon"] = "телефон"
	mappings["тел"] = "телефон"
	mappings["tel"] = "телефон"

	// Passport
	mappings["паспорт"] = "паспорт"
	mappings["passport"] = "passport"
	mappings["pasport"] = "паспорт"

	// Tax ID
	mappings["ідентифікаційний"] = "ідентифікаційний"
	mappings["ідентифікаційний номер"] = "ідентифікаційний"
	mappings["інн"] = "ідентифікаційний"
	mappings["taxid"] = "taxid"
	mappings["tax id"] = "taxid"
	mappings["id"] = "id"
	mappings["id nomer"] = "ідентифікаційний"

	// Apartment
	mappings["квартира"] = "квартира"
	mappings["apartment"] = "apartment"
	mappings["kv."] = "квартира"
	mappings["кв."] = "квартира"

	// Disability
	mappings["інвалідність"] = "інвалідність"
	mappings["invalіdnist"] = "інвалідність"
	mappings["invalidnist"] = "інвалідність"
	mappings["disability"] = "disability"

	return mappings
}
