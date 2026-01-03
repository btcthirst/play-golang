package main

import (
	"fmt"
	"strconv"

	"github.com/xuri/excelize/v2"
)

func main() {
	f := excelize.NewFile()
	fval := 123.45
	f.SetCellDefault("Sheet1", "A1", strconv.FormatFloat(fval, 'f', -1, 64))
	f.SaveAs("test_default.xlsx")

	f2, _ := excelize.OpenFile("test_default.xlsx")
	t, _ := f2.GetCellType("Sheet1", "A1")
	fmt.Println("Type of A1 (SetCellDefault):", t)
	fmt.Println("CellTypeNumber:", excelize.CellTypeNumber)
}
