package main

import (
	"fmt"
	"strings"

	"github.com/xuri/excelize/v2"
)

func main() {
	f, _ := excelize.OpenFile("2024/нарахування24.xlsx")
	defer f.Close()

	sheet := "січень"
	rows, _ := f.GetRows(sheet)
	for r, row := range rows {
		for c, col := range row {
			if strings.Contains(col, "2023") || strings.Contains(col, "2024") {
				cell, _ := excelize.CoordinatesToCellName(c+1, r+1)
				fmt.Printf("Sheet %s: Found '%s' in %s\n", sheet, col, cell)
			}
		}
		if r > 10 {
			break
		}
	}
}
