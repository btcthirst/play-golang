package main

import (
	"fmt"

	"github.com/xuri/excelize/v2"
)

func main() {
	f, _ := excelize.OpenFile("2024/нарахування24.xlsx")
	defer f.Close()

	t, _ := f.GetCellType("грудень", "P7")
	fmt.Println("December P7 Type:", t)

	val, _ := f.GetCellValue("грудень", "P7", excelize.Options{RawCellValue: true})
	fmt.Println("December P7 Raw Value:", val)
}
