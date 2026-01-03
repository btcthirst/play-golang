package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/xuri/excelize/v2"
)

func main() {
	filePath := "2024/відомість по 311-24.xlsx"
	f, err := excelize.OpenFile(filePath)
	if err != nil {
		fmt.Printf("Error opening file: %v\n", err)
		os.Exit(1)
	}
	defer f.Close()

	months := []string{"січень", "лютий", "березень", "квітень", "травень", "червень", "лип", "Серп", "верес", "жовт", "Листоп", "Груд"}
	monthNamesFull := []string{"січень", "лютий", "березень", "квітень", "травень", "червень", "липень", "серпень", "вересень", "жовтень", "листопад", "грудень"}

	sheetList := f.GetSheetList()
	sheetMap := make(map[string]bool)
	for _, s := range sheetList {
		sheetMap[s] = true
	}

	for i, month := range months {
		if !sheetMap[month] {
			fmt.Printf("Skipping missing sheet: %s\n", month)
			continue
		}
		fmt.Printf("Processing sheet: %s\n", month)

		// 1. Update S1 in "січень"
		if month == "січень" {
			val, _ := f.GetCellValue(month, "S1")
			if strings.Contains(val, "2023") {
				f.SetCellValue(month, "S1", strings.Replace(val, "2023", "2024", -1))
			}
		}

		// 2. Update year in headers/footers (search all cells for "2023")
		rows, err := f.GetRows(month)
		if err != nil {
			fmt.Printf("Error reading '%s': %v\n", month, err)
			continue
		}

		for r, row := range rows {
			for c, col := range row {
				if strings.Contains(col, "2023") {
					cell, _ := excelize.CoordinatesToCellName(c+1, r+1)
					// Check if it's a formula or value
					formula, _ := f.GetCellFormula(month, cell)
					if formula != "" {
						newFormula := strings.Replace(formula, "2023", "2024", -1)
						f.SetCellFormula(month, cell, newFormula)
					} else {
						newVal := strings.Replace(col, "2023", "2024", -1)
						f.SetCellValue(month, cell, newVal)
					}
				}
			}
		}

		// 3. Clear data while preserving formulas (Row 7 onwards)
		// We find the total row by looking for "SUM" in column D or F
		totalRow := -1
		for r := 7; r <= len(rows); r++ {
			cellD := fmt.Sprintf("D%d", r)
			formulaD, _ := f.GetCellFormula(month, cellD)
			cellF := fmt.Sprintf("F%d", r)
			formulaF, _ := f.GetCellFormula(month, cellF)

			if strings.Contains(strings.ToUpper(formulaD), "SUM") || strings.Contains(strings.ToUpper(formulaF), "SUM") {
				totalRow = r
				break
			}
		}

		if totalRow != -1 {
			fmt.Printf("  Clearing data from row 7 to %d\n", totalRow-1)
			// Columns to clear: A (№пп), B (Постачальник), C (Дата), D (Сума), G, H, I, J, K, L (Account columns)
			colsToClear := []string{"A", "B", "C", "D", "G", "H", "I", "J", "K", "L"}
			for r := 7; r < totalRow; r++ {
				for _, col := range colsToClear {
					cell := fmt.Sprintf("%s%d", col, r)
					formula, _ := f.GetCellFormula(month, cell)
					if formula == "" {
						f.SetCellValue(month, cell, nil)
					}
				}
			}
		} else {
			fmt.Printf("  WARNING: Total row not found in sheet %s\n", month)
		}

		// 4. Update Balance Labels
		// Header (A4)
		headerCell := "A4"
		if month == "січень" {
			f.SetCellValue(month, headerCell, "Сальдо на 01.01.2024р")
		} else {
			prevMonthName := monthNamesFull[i-1]
			f.SetCellValue(month, headerCell, fmt.Sprintf("Сальдо на %s 2024р", prevMonthName))
		}

		// Footer (Search for "Сальдо на" in column E near totalRow)
		currentMonthName := monthNamesFull[i]
		footerFound := false
		for r := totalRow; r <= totalRow+5 && r <= len(rows); r++ {
			cellE := fmt.Sprintf("E%d", r)
			valE, _ := f.GetCellValue(month, cellE)
			if strings.Contains(valE, "Сальдо на") {
				f.SetCellValue(month, cellE, fmt.Sprintf("Сальдо на %s 2024р", currentMonthName))
				footerFound = true
				break
			}
		}
		if !footerFound {
			fmt.Printf("  WARNING: Footer balance label not found in sheet %s\n", month)
		}
	}

	// Save changes
	if err := f.Save(); err != nil {
		fmt.Printf("Error saving file: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("Successfully modified відомість по 311-24.xlsx")
}
