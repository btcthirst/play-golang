package main

import (
	"fmt"

	"github.com/xuri/excelize/v2"
)

func main() {
	f, err := excelize.OpenFile("2024/відомість по 311-24.xlsx")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer f.Close()

	sheet := "січень"

	// Check S1
	s1, _ := f.GetCellValue(sheet, "S1")
	fmt.Printf("S1 Value: %s\n", s1)

	// Inspect bottom rows
	rows, _ := f.GetRows(sheet)
	startRow := 60
	for r := startRow; r < len(rows); r++ {
		row := rows[r]
		for c, col := range row {
			cell, _ := excelize.CoordinatesToCellName(c+1, r+1)
			formula, _ := f.GetCellFormula(sheet, cell)
			if formula != "" {
				fmt.Printf("%s: Formula='%s', Value='%s'\n", cell, formula, col)
			} else if col != "" {
				fmt.Printf("%s: Value='%s'\n", cell, col)
			}
		}
		fmt.Println("---")
	}
}
