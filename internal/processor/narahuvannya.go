package processor

import (
	"fmt"
	"strings"

	"play-golang/internal/config"
	"play-golang/internal/excel"

	"github.com/xuri/excelize/v2"
)

// ProcessNarahuvannya handles modifications for нарахуванняXX.xlsx.
func ProcessNarahuvannya(filePath, sourceYear, targetYear string) error {
	f, err := excelize.OpenFile(filePath)
	if err != nil {
		return err
	}
	defer f.Close()

	for i, month := range config.Months {
		fmt.Printf("Processing sheet: %s\n", month)

		// Data copying/referencing logic
		if month == config.SheetSichen {
			for r := config.StartRowData; r <= config.EndRowNarahuvannya; r++ {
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
			prevMonth := config.Months[i-1]
			for r := config.StartRowData; r <= config.EndRowNarahuvannya; r++ {
				cell := fmt.Sprintf("B%d", r)
				f.SetCellFormula(month, cell, fmt.Sprintf("'%s'!%s", prevMonth, cell))
			}
		}

		// Clear columns K, L, M, O
		colsToClear := []string{"K", "L", "M", "O"}
		for r := config.StartRowData; r <= config.EndRowNarahuvannya; r++ {
			for _, col := range colsToClear {
				cell := fmt.Sprintf("%s%d", col, r)
				f.SetCellValue(month, cell, nil)
			}
		}

		// Update year in headers
		for r := config.HeaderRowStart; r <= config.HeaderRowEnd; r++ {
			cells, _ := f.GetRows(month)
			if r <= len(cells) {
				for c, val := range cells[r-1] {
					if strings.Contains(val, sourceYear) {
						cellName, _ := excelize.CoordinatesToCellName(c+1, r)
						f.SetCellValue(month, cellName, strings.Replace(val, sourceYear, targetYear, -1))
					}
				}
			}
		}
	}

	// Update "Лист1"
	sheet1 := config.SheetList1
	rows, _ := f.GetRows(sheet1)
	for r, row := range rows {
		for c, col := range row {
			if strings.Contains(col, sourceYear) {
				cell, _ := excelize.CoordinatesToCellName(c+1, r+1)
				f.SetCellValue(sheet1, cell, strings.Replace(col, sourceYear, targetYear, -1))
			}
		}
	}

	return f.Save()
}
