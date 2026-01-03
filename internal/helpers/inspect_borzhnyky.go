package main

import (
	"fmt"

	"github.com/xuri/excelize/v2"
)

func main() {
	f, err := excelize.OpenFile("2024/нборжники24.xlsx")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer f.Close()

	sheet := "Січень"
	rows, _ := f.GetRows(sheet)
	for r := 0; r < 5 && r < len(rows); r++ {
		row := rows[r]
		for c, col := range row {
			cell, _ := excelize.CoordinatesToCellName(c+1, r+1)
			formula, _ := f.GetCellFormula(sheet, cell)
			if formula != "" {
				fmt.Printf("%s: Formula='%s', Value='%s'\n", cell, formula, col)
			}
		}
	}
}
