package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/xuri/excelize/v2"
)

func main() {
	filePath := "2024/нарахування24.xlsx"
	f, err := excelize.OpenFile(filePath)
	if err != nil {
		fmt.Printf("Error opening file: %v\n", err)
		os.Exit(1)
	}
	defer f.Close()

	months := []string{"січень", "лютий", "березень", "квітень", "травень", "червень", "липень", "серпень", "вересень", "жовтень", "листопад", "грудень"}

	// 1. Process each month
	for i, month := range months {
		fmt.Printf("Processing sheet: %s\n", month)

		// Get current sheet rows to know how many rows to process
		rows, err := f.GetRows(month)
		if err != nil {
			fmt.Printf("Error reading '%s': %v\n", month, err)
			continue
		}
		rowCount := len(rows)

		// Clear columns K, L, M, O for all months (starting from row 7)
		for r := 7; r <= rowCount; r++ {
			f.SetCellValue(month, fmt.Sprintf("K%d", r), nil)
			f.SetCellValue(month, fmt.Sprintf("L%d", r), nil)
			f.SetCellValue(month, fmt.Sprintf("M%d", r), nil)
			f.SetCellValue(month, fmt.Sprintf("O%d", r), nil)
		}

		if month == "січень" {
			// Copy from December to January
			for r := 7; r <= rowCount; r++ {
				// ПІБ: B from December to B in January
				copyCell(f, "грудень", fmt.Sprintf("B%d", r), month, fmt.Sprintf("B%d", r))

				// Д-Т: P from December to D in January
				copyCell(f, "грудень", fmt.Sprintf("P%d", r), month, fmt.Sprintf("D%d", r))

				// К-Т: Q from December to E in January
				copyCell(f, "грудень", fmt.Sprintf("Q%d", r), month, fmt.Sprintf("E%d", r))
			}
		} else {
			// Set references for ПІБ to previous month
			prevMonth := months[i-1]
			for r := 7; r <= rowCount; r++ {
				formula := fmt.Sprintf("='%s'!B%d", prevMonth, r)
				f.SetCellFormula(month, fmt.Sprintf("B%d", r), formula)
				// We should also copy the style for ПІБ from the previous month to keep it consistent
				styleID, _ := f.GetCellStyle(prevMonth, fmt.Sprintf("B%d", r))
				f.SetCellStyle(month, fmt.Sprintf("B%d", r), fmt.Sprintf("B%d", r), styleID)
			}
		}

		// Update year in header (Search in first 5 rows)
		for r := 1; r <= 5 && r <= rowCount; r++ {
			row := rows[r-1]
			for c, col := range row {
				if strings.Contains(col, "2023") {
					newVal := strings.Replace(col, "2023", "2024", -1)
					cell, _ := excelize.CoordinatesToCellName(c+1, r)
					f.SetCellValue(month, cell, newVal)
				}
			}
		}
	}

	// 3. Update year in "Лист1"
	sheet1 := "Лист1"
	rows1, err := f.GetRows(sheet1)
	if err == nil {
		for r, row := range rows1 {
			for c, col := range row {
				if strings.Contains(col, "за 2023 год") {
					newVal := strings.Replace(col, "2023", "2024", -1)
					cell, _ := excelize.CoordinatesToCellName(c+1, r+1)
					f.SetCellValue(sheet1, cell, newVal)
				}
			}
		}
	}

	// Save changes
	if err := f.Save(); err != nil {
		fmt.Printf("Error saving file: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("Successfully modified нарахування24.xlsx with style preservation")
}

func copyCell(f *excelize.File, srcSheet, srcCell, dstSheet, dstCell string) {
	// Copy value (raw)
	val, _ := f.GetCellValue(srcSheet, srcCell, excelize.Options{RawCellValue: true})

	// Clean and parse as float to ensure it's stored as a number in Excel
	cleanVal := strings.TrimSpace(strings.Replace(val, ",", ".", -1))
	if fval, err := strconv.ParseFloat(cleanVal, 64); err == nil {
		f.SetCellValue(dstSheet, dstCell, fval)
	} else {
		f.SetCellValue(dstSheet, dstCell, val)
	}

	// Copy style
	styleID, err := f.GetCellStyle(srcSheet, srcCell)
	if err == nil {
		f.SetCellStyle(dstSheet, dstCell, dstCell, styleID)
	}
}
