package creator

import (
	"fmt"
	"math/rand"
	"time"
)

// Ukrainian names database
var (
	firstNames = []string{
		"Олександр", "Андрій", "Михайло", "Дмитро", "Іван",
		"Сергій", "Василь", "Петро", "Юрій", "Володимир",
		"Олена", "Ірина", "Тетяна", "Наталія", "Марія",
		"Галина", "Людмила", "Віра", "Світлана", "Юлія",
	}

	lastNames = []string{
		"Шевченко", "Коваленко", "Бондаренко", "Ткаченко", "Кравченко",
		"Мельник", "Петренко", "Козак", "Іваненко", "Савченко",
		"Морозов", "Поліщук", "Литвин", "Павленко", "Гончаренко",
		"Григоренко", "Романенко", "Семенов", "Дмитренко", "Сидоренко",
	}

	patronymics = []string{
		"Олександрович", "Андрійович", "Михайлович", "Дмитрович", "Іванович",
		"Сергійович", "Васильович", "Петрович", "Юрійович", "Володимирович",
		"Олександрівна", "Андріївна", "Михайлівна", "Дмитрівна", "Іванівна",
		"Сергіївна", "Василівна", "Петрівна", "Юріївна", "Володимирівна",
	}

	disabilities = []string{
		"I група", "II група", "III група", "немає", "дитина-інвалід",
	}
)

func init() {
	rand.Seed(time.Now().UnixNano())
}

// PersonData represents a person's information
type PersonData struct {
	FirstName  string
	LastName   string
	Patronymic string
	FullName   string
	Phone      string
	Passport   string
	TaxID      string
	Apartment  string
	Disability string
}

// GeneratePersonData generates random Ukrainian person data
func GeneratePersonData() *PersonData {
	firstName := firstNames[rand.Intn(len(firstNames))]
	lastName := lastNames[rand.Intn(len(lastNames))]
	patronymic := patronymics[rand.Intn(len(patronymics))]

	return &PersonData{
		FirstName:  firstName,
		LastName:   lastName,
		Patronymic: patronymic,
		FullName:   fmt.Sprintf("%s %s %s", lastName, firstName, patronymic),
		Phone:      generatePhone(),
		Passport:   generatePassport(),
		TaxID:      generateTaxID(),
		Apartment:  generateApartment(),
		Disability: disabilities[rand.Intn(len(disabilities))],
	}
}

// generatePhone generates a Ukrainian phone number
func generatePhone() string {
	// Format: +380XX XXX XX XX
	operators := []string{"67", "68", "96", "97", "98", "50", "66", "95", "99", "63"}
	operator := operators[rand.Intn(len(operators))]
	return fmt.Sprintf("+380%s %03d %02d %02d",
		operator,
		rand.Intn(1000),
		rand.Intn(100),
		rand.Intn(100))
}

// generatePassport generates a Ukrainian passport number
func generatePassport() string {
	// Format: AA XXXXXX (two letters, 6 digits)
	letters := "АБВГДЕЖЗІКЛМНОПРСТУФХЦЧШЩЮЯ"
	letter1 := letters[rand.Intn(len(letters))]
	letter2 := letters[rand.Intn(len(letters))]
	return fmt.Sprintf("%c%c %06d", letter1, letter2, rand.Intn(1000000))
}

// generateTaxID generates a Ukrainian tax identification number
func generateTaxID() string {
	// Format: 10 digits
	return fmt.Sprintf("%010d", rand.Int63n(10000000000))
}

// generateApartment generates an apartment number
func generateApartment() string {
	return fmt.Sprintf("%d", rand.Intn(200)+1)
}
