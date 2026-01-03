package processor

import (
	"fmt"
	"strings"

	"github.com/xuri/excelize/v2"
)

// ProcessVidomist handles modifications for відомість по 311-XX.xlsx.
func ProcessVidomist(filePath, sourceYear, targetYear string) error {
	f, err := excelize.OpenFile(filePath)
	if err != nil {
		return err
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
			if strings.Contains(val, sourceYear) {
				f.SetCellValue(month, "S1", strings.Replace(val, sourceYear, targetYear, -1))
			}
		}

		// 2. Update year in headers/footers
		rows, err := f.GetRows(month)
		if err != nil {
			fmt.Printf("Error reading '%s': %v\n", month, err)
			continue
		}

		for r, row := range rows {
			for c, col := range row {
				if strings.Contains(col, sourceYear) {
					cell, _ := excelize.CoordinatesToCellName(c+1, r+1)
					formula, _ := f.GetCellFormula(month, cell)
					if formula != "" {
						f.SetCellFormula(month, cell, strings.Replace(formula, sourceYear, targetYear, -1))
					} else {
						f.SetCellValue(month, cell, strings.Replace(col, sourceYear, targetYear, -1))
					}
				}
			}
		}

		// 3. Clear data while preserving formulas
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
		}

		// 4. Update Balance Labels
		headerCell := "A4"
		if month == "січень" {
			f.SetCellValue(month, headerCell, fmt.Sprintf("Сальдо на 01.01.%sр", targetYear))
		} else {
			prevMonthName := monthNamesFull[i-1]
			f.SetCellValue(month, headerCell, fmt.Sprintf("Сальдо на %s %sр", prevMonthName, targetYear))
		}

		currentMonthName := monthNamesFull[i]
		for r := totalRow; r <= totalRow+5 && r <= len(rows); r++ {
			cellE := fmt.Sprintf("E%d", r)
			valE, _ := f.GetCellValue(month, cellE)
			if strings.Contains(valE, "Сальдо на") {
				f.SetCellValue(month, cellE, fmt.Sprintf("Сальдо на %s %sр", currentMonthName, targetYear))
				break
			}
		}
	}

	return f.Save()
}
