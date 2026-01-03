package main

import (
	"fmt"
	"strings"

	"github.com/xuri/excelize/v2"
)

func main() {
	f, err := excelize.OpenFile("2024/відомість по 311-24.xlsx")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer f.Close()

	fmt.Println("--- Verification for відомість по 311-24.xlsx ---")

	// 1. Check S1 in січень
	s1, _ := f.GetCellValue("січень", "S1")
	fmt.Printf("Sheet січень, S1: %s\n", s1)
	if s1 != "01.01.2024" {
		fmt.Printf("ERROR: S1 is not 01.01.2024\n")
	}

	// 2. Check data clearing and formula preservation in січень
	fmt.Println("\nChecking data clearing in січень:")
	// Row 7 was data
	b7, _ := f.GetCellValue("січень", "B7")
	d7, _ := f.GetCellValue("січень", "D7")
	f7_formula, _ := f.GetCellFormula("січень", "F7")
	f7_val, _ := f.GetCellValue("січень", "F7")

	fmt.Printf("B7 (Data): '%s' (Expected empty)\n", b7)
	fmt.Printf("D7 (Data): '%s' (Expected empty)\n", d7)
	fmt.Printf("F7 (Formula): '%s' (Expected D7)\n", f7_formula)
	fmt.Printf("F7 (Value): '%s' (Expected 0 or empty)\n", f7_val)

	// 3. Check year update in header/footer
	a4, _ := f.GetCellValue("січень", "A4")
	fmt.Printf("\nSheet січень, A4 (Header): %s\n", a4)
	if a4 != "Сальдо на 01.01.2024р" {
		fmt.Printf("ERROR: A4 is not 'Сальдо на 01.01.2024р'\n")
	}

	// Find footer in січень
	rows, _ := f.GetRows("січень")
	for r := 70; r < len(rows); r++ {
		cellE := fmt.Sprintf("E%d", r+1)
		valE, _ := f.GetCellValue("січень", cellE)
		if strings.Contains(valE, "Сальдо на") {
			fmt.Printf("Sheet січень, %s (Footer): %s\n", cellE, valE)
			if valE != "Сальдо на січень 2024р" {
				fmt.Printf("ERROR: Footer is not 'Сальдо на січень 2024р'\n")
			}
			break
		}
	}

	// Check лютий
	fmt.Println("\nChecking лютий:")
	a4_feb, _ := f.GetCellValue("лютий", "A4")
	fmt.Printf("Sheet лютий, A4 (Header): %s\n", a4_feb)
	if a4_feb != "Сальдо на січень 2024р" {
		fmt.Printf("ERROR: A4 is not 'Сальдо на січень 2024р'\n")
	}

	rows_feb, _ := f.GetRows("лютий")
	for r := 60; r < len(rows_feb); r++ {
		cellE := fmt.Sprintf("E%d", r+1)
		valE, _ := f.GetCellValue("лютий", cellE)
		if strings.Contains(valE, "Сальдо на") {
			fmt.Printf("Sheet лютий, %s (Footer): %s\n", cellE, valE)
			if valE != "Сальдо на лютий 2024р" {
				fmt.Printf("ERROR: Footer is not 'Сальдо на лютий 2024р'\n")
			}
			break
		}
	}
}
