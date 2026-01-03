package main

import (
	"fmt"

	"github.com/xuri/excelize/v2"
)

func main() {
	f, _ := excelize.OpenFile("2024/нарахування24.xlsx")
	defer f.Close()

	fval := 64.26 // same as G7

	f.SetCellValue("січень", "H7", fval)

	tH, _ := f.GetCellType("січень", "H7")
	fmt.Println("Type of H7 (SetCellValue float):", tH)

	// Try SetCellFloat
	f.SetCellFloat("січень", "I7", fval, -1, 64)
	tI, _ := f.GetCellType("січень", "I7")
	fmt.Println("Type of I7 (SetCellFloat):", tI)
}
