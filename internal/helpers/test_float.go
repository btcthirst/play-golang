package main

import (
	"fmt"

	"github.com/xuri/excelize/v2"
)

func main() {
	f := excelize.NewFile()
	f.SetCellValue("Sheet1", "A1", 123.45)
	f.SaveAs("test.xlsx")

	f2, _ := excelize.OpenFile("test.xlsx")
	t, _ := f2.GetCellType("Sheet1", "A1")
	fmt.Println("Type of A1 (123.45):", t)
	fmt.Println("CellTypeNumber:", excelize.CellTypeNumber)
}
