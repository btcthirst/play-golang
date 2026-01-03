package main

import (
	"fmt"

	"github.com/xuri/excelize/v2"
)

func main() {
	f, err := excelize.OpenFile("2024/нарахування24.xlsx")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer f.Close()

	fmt.Println("--- Modified File (2024/нарахування24.xlsx) ---")

	// Check January D7
	val, _ := f.GetCellValue("січень", "D7")
	raw, _ := f.GetCellValue("січень", "D7", excelize.Options{RawCellValue: true})
	cellType, _ := f.GetCellType("січень", "D7")
	styleID, _ := f.GetCellStyle("січень", "D7")

	fmt.Printf("D7 Formatted: %s\n", val)
	fmt.Printf("D7 Raw: %s\n", raw)
	fmt.Printf("D7 Type: %v (1=String, 3=Number, 6=Number?)\n", cellType)
	fmt.Printf("D7 Style ID: %d\n", styleID)

	// Check another cell that is "correct" (e.g. Row 6 header or some other cell)
	// Let's check G7 (area) which might have a comma if it's a number
	valG, _ := f.GetCellValue("січень", "G7")
	rawG, _ := f.GetCellValue("січень", "G7", excelize.Options{RawCellValue: true})
	typeG, _ := f.GetCellType("січень", "G7")
	styleG, _ := f.GetCellStyle("січень", "G7")

	fmt.Printf("\nG7 Formatted: %s\n", valG)
	fmt.Printf("G7 Raw: %s\n", rawG)
	fmt.Printf("G7 Type: %v\n", typeG)
	fmt.Printf("G7 Style ID: %d\n", styleG)
}
