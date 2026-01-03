package main

import (
	"fmt"

	"github.com/xuri/excelize/v2"
)

func main() {
	f := excelize.NewFile()
	f.SetCellFloat("Sheet1", "A1", 123.45, 2, 64)
	t, _ := f.GetCellType("Sheet1", "A1")
	fmt.Println("Type of A1 (SetCellFloat):", t)
	fmt.Println("CellTypeNumber:", excelize.CellTypeNumber)
}
