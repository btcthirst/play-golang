package processor

import (
	"fmt"
	"strings"

	"play-golang/internal/excel"

	"github.com/xuri/excelize/v2"
)

// ProcessNarahuvannya handles modifications for нарахування24.xlsx.
func ProcessNarahuvannya(filePath string) error {
	f, err := excelize.OpenFile(filePath)
	if err != nil {
		return err
	}
	defer f.Close()

	months := []string{"січень", "лютий", "березень", "квітень", "травень", "червень", "липень", "серпень", "вересень", "жовтень", "листопад", "грудень"}

	for i, month := range months {
		fmt.Printf("Processing sheet: %s\n", month)

		// Data copying/referencing logic
		if month == "січень" {
			for r := 7; r <= 221; r++ {
				// B -> B
				cellB := fmt.Sprintf("B%d", r)
				excel.CopyCell(f, "грудень", cellB, month, cellB)
				// P -> D
				cellP := fmt.Sprintf("P%d", r)
				cellD := fmt.Sprintf("D%d", r)
				excel.CopyCell(f, "грудень", cellP, month, cellD)
				// Q -> E
				cellQ := fmt.Sprintf("Q%d", r)
				cellE := fmt.Sprintf("E%d", r)
				excel.CopyCell(f, "грудень", cellQ, month, cellE)
			}
		} else {
			prevMonth := months[i-1]
			for r := 7; r <= 221; r++ {
				cell := fmt.Sprintf("B%d", r)
				f.SetCellFormula(month, cell, fmt.Sprintf("'%s'!%s", prevMonth, cell))
			}
		}

		// Clear columns K, L, M, O
		colsToClear := []string{"K", "L", "M", "O"}
		for r := 7; r <= 221; r++ {
			for _, col := range colsToClear {
				cell := fmt.Sprintf("%s%d", col, r)
				f.SetCellValue(month, cell, nil)
			}
		}

		// Update year in headers
		for r := 1; r <= 5; r++ {
			row, _ := f.GetRowOutlineLevel(month, r)
			_ = row // unused
			cells, _ := f.GetRows(month)
			if r <= len(cells) {
				for c, val := range cells[r-1] {
					if strings.Contains(val, "2023") {
						cellName, _ := excelize.CoordinatesToCellName(c+1, r)
						f.SetCellValue(month, cellName, strings.Replace(val, "2023", "2024", -1))
					}
				}
			}
		}
	}

	// Update "Лист1"
	sheet1 := "Лист1"
	rows, _ := f.GetRows(sheet1)
	for r, row := range rows {
		for c, col := range row {
			if strings.Contains(col, "2023") {
				cell, _ := excelize.CoordinatesToCellName(c+1, r+1)
				f.SetCellValue(sheet1, cell, strings.Replace(col, "2023", "2024", -1))
			}
		}
	}

	return f.Save()
}
