package main

import (
	"fmt"
	"log"
	"math/rand"
	"os"
	"path/filepath"
	"time"

	"github.com/fumiama/go-docx"
	"github.com/xuri/excelize/v2"
)

type Person struct {
	PIB      string
	Phone    string
	Passport string
	INN      string
}

var firstNames = []string{"Іван", "Петро", "Сидір", "Андрій", "Олексій"}
var lastNames = []string{"Іванов", "Петров", "Сидоров", "Андрієнко", "Олексієнко"}
var patronymics = []string{"Іванович", "Петрович", "Сидорович", "Андрійович", "Олексійович"}

func generatePerson(fixedPIB string) Person {
	pib := fixedPIB
	if pib == "" {
		fn := firstNames[rand.Intn(len(firstNames))]
		ln := lastNames[rand.Intn(len(lastNames))]
		pt := patronymics[rand.Intn(len(patronymics))]
		pib = fmt.Sprintf("%s %s %s", ln, fn, pt)
	}

	return Person{
		PIB:      pib,
		Phone:    fmt.Sprintf("0%d", rand.Intn(900000000)+100000000),
		Passport: fmt.Sprintf("AB%d", rand.Intn(900000)+100000),
		INN:      fmt.Sprintf("%d", rand.Intn(9000000000)+1000000000),
	}
}

func main() {
	rand.Seed(time.Now().UnixNano())

	workDir := "workdir"
	if err := os.MkdirAll(workDir, 0755); err != nil {
		log.Fatalf("Failed to create workdir: %v", err)
	}

	// Create specific test cases with duplicates
	// Person 1: Ivanov Ivan Ivanovich - appears in multiple files with different data
	p1 := "Іванов Іван Іванович"

	// File 1: XLSX
	persons1 := []Person{
		generatePerson(p1),
		generatePerson(""),
		generatePerson(""),
	}
	createXLSX(filepath.Join(workDir, "data_1.xlsx"), persons1)

	// File 2: DOCX
	persons2 := []Person{
		generatePerson(p1), // Duplicate PIB, different random data (Phone/Passport/INN will differ)
		generatePerson(""),
	}
	createDOCX(filepath.Join(workDir, "data_2.docx"), persons2)

	// File 3: XLSX
	persons3 := []Person{
		generatePerson(""),
		generatePerson(p1), // Another duplicate
	}
	createXLSX(filepath.Join(workDir, "data_3.xlsx"), persons3)
}

func createXLSX(filename string, persons []Person) error {
	f := excelize.NewFile()
	defer f.Close()

	index, err := f.NewSheet("Sheet1")
	if err != nil {
		return err
	}

	headers := []string{"No", "ПІБ", "Телефон", "Паспорт", "INN"}
	for i, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue("Sheet1", cell, h)
	}

	for i, p := range persons {
		row := i + 2
		f.SetCellValue("Sheet1", fmt.Sprintf("A%d", row), i+1)
		f.SetCellValue("Sheet1", fmt.Sprintf("B%d", row), p.PIB)
		f.SetCellValue("Sheet1", fmt.Sprintf("C%d", row), p.Phone)
		f.SetCellValue("Sheet1", fmt.Sprintf("D%d", row), p.Passport)
		f.SetCellValue("Sheet1", fmt.Sprintf("E%d", row), p.INN)
	}

	f.SetActiveSheet(index)
	return f.SaveAs(filename)
}

func createDOCX(filename string, persons []Person) error {
	w := docx.New()

	// Add a table
	// go-docx support for tables is limited, but let's try to use what's available or simulate it.
	// Looking at the library, it has AddTable.

	// AddTable(rows, cols, width, borders)
	// We'll use 0 for width (auto?) and nil for borders.
	// 4500 is roughly page width in twips? Or maybe 0 works.
	table := w.AddTable(len(persons)+1, 5, 4500, nil)

	// Headers
	headers := []string{"No", "ПІБ", "Телефон", "Паспорт", "INN"}
	for i, h := range headers {
		table.TableRows[0].TableCells[i].AddParagraph().AddText(h)
	}

	// Data
	for i, p := range persons {
		row := table.TableRows[i+1]
		row.TableCells[0].AddParagraph().AddText(fmt.Sprintf("%d", i+1))
		row.TableCells[1].AddParagraph().AddText(p.PIB)
		row.TableCells[2].AddParagraph().AddText(p.Phone)
		row.TableCells[3].AddParagraph().AddText(p.Passport)
		row.TableCells[4].AddParagraph().AddText(p.INN)
	}

	f, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer f.Close()

	_, err = w.WriteTo(f)
	return err
}
