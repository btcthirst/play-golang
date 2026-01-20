package processor

import (
	"fmt"
	"play-golang/internal/config"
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

	sheetList := f.GetSheetList()
	sheetMap := make(map[string]bool)
	for _, s := range sheetList {
		sheetMap[s] = true
	}

	for i, month := range config.Months {
		if !sheetMap[month] {
			fmt.Printf("Skipping missing sheet: %s\n", month)
			continue
		}
		fmt.Printf("Processing sheet: %s\n", month)

		// 1. Update S1 in "січень"
		if month == config.SheetSichen {
			updateYearCell(f, month, sourceYear, targetYear)
		}

		// 2. Update year in headers/footers
		updateHeadersAndFooters(f, month, sourceYear, targetYear)

		// 3. Clear data while preserving formulas
		totalRow := clearDataPreservingFormulas(f, month)

		// 4. Update Balance Labels
		updateBalanceLabels(f, month, i, totalRow, targetYear)
	}

	return f.Save()
}

func updateYearCell(f *excelize.File, month, sourceYear, targetYear string) {
	val, _ := f.GetCellValue(month, config.CellYearLocation)
	if strings.Contains(val, sourceYear) {
		f.SetCellValue(month, config.CellYearLocation, strings.Replace(val, sourceYear, targetYear, -1))
	}
}

func updateHeadersAndFooters(f *excelize.File, month, sourceYear, targetYear string) {
	rows, err := f.GetRows(month)
	if err != nil {
		fmt.Printf("Error reading '%s': %v\n", month, err)
		return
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
}

func clearDataPreservingFormulas(f *excelize.File, month string) int {
	rows, _ := f.GetRows(month)
	totalRow := -1
	for r := config.StartRowData; r <= len(rows); r++ {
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
		for r := config.StartRowData; r < totalRow; r++ {
			for _, col := range colsToClear {
				cell := fmt.Sprintf("%s%d", col, r)
				formula, _ := f.GetCellFormula(month, cell)
				if formula == "" {
					f.SetCellValue(month, cell, nil)
				}
			}
		}
	}
	return totalRow
}

func updateBalanceLabels(f *excelize.File, month string, monthIndex, totalRow int, targetYear string) {
	headerCell := config.CellBalanceHeader
	if month == config.SheetSichen {
		f.SetCellValue(month, headerCell, fmt.Sprintf("Сальдо на 01.01.%sр", targetYear))
	} else {
		prevMonthName := config.MonthNamesFull[monthIndex-1]
		f.SetCellValue(month, headerCell, fmt.Sprintf("Сальдо на %s %sр", prevMonthName, targetYear))
	}

	currentMonthName := config.MonthNamesFull[monthIndex]
	rows, _ := f.GetRows(month)
	for r := totalRow; r <= totalRow+5 && r <= len(rows); r++ {
		cellE := fmt.Sprintf("E%d", r)
		valE, _ := f.GetCellValue(month, cellE)
		if strings.Contains(valE, "Сальдо на") {
			f.SetCellValue(month, cellE, fmt.Sprintf("Сальдо на %s %sр", currentMonthName, targetYear))
			break
		}
	}
}
