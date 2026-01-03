package main

import (
	"fmt"

	"github.com/xuri/excelize/v2"
)

func main() {
	fmt.Println("CellTypeNumber:", excelize.CellTypeNumber)
	fmt.Println("CellTypeSharedString:", excelize.CellTypeSharedString)
	fmt.Println("CellTypeUnset:", excelize.CellTypeUnset)

	f, _ := excelize.OpenFile("2024/нарахування24.xlsx")
	defer f.Close()

	t, _ := f.GetCellType("січень", "D7")
	fmt.Println("D7 Type:", t)

	tG, _ := f.GetCellType("січень", "G7")
	fmt.Println("G7 Type:", tG)
}
