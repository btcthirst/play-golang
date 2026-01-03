package main

import (
	"fmt"

	"github.com/xuri/excelize/v2"
)

func main() {
	f, err := excelize.OpenFile("нарахування23.xlsx")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer f.Close()

	fmt.Println("--- Original File (нарахування23.xlsx) ---")

	// Check December P7
	typeP, _ := f.GetCellType("грудень", "P7")
	valP, _ := f.GetCellValue("грудень", "P7", excelize.Options{RawCellValue: true})
	fmt.Printf("P7 Type: %v\n", typeP)
	fmt.Printf("P7 Raw Value: %s\n", valP)

	// Check December G7
	typeG, _ := f.GetCellType("грудень", "G7")
	valG, _ := f.GetCellValue("грудень", "G7", excelize.Options{RawCellValue: true})
	fmt.Printf("G7 Type: %v\n", typeG)
	fmt.Printf("G7 Raw Value: %s\n", valG)
}
