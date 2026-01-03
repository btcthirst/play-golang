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

	fmt.Println("--- Verification ---")

	// Check January
	fmt.Println("\nSheet: січень")
	b7, _ := f.GetCellValue("січень", "B7")
	d7, _ := f.GetCellValue("січень", "D7")
	e7, _ := f.GetCellValue("січень", "E7")
	k7, _ := f.GetCellValue("січень", "K7")
	l7, _ := f.GetCellValue("січень", "L7")
	m7, _ := f.GetCellValue("січень", "M7")
	o7, _ := f.GetCellValue("січень", "O7")
	styleID, _ := f.GetCellStyle("січень", "D7")

	fmt.Printf("B7 (ПІБ): %s\n", b7)
	fmt.Printf("D7 (Д-Т): %s\n", d7)
	fmt.Printf("E7 (К-Т): %s\n", e7)
	fmt.Printf("K7 (Пільгова сума): '%s'\n", k7)
	fmt.Printf("L7 (сплачені суми): '%s'\n", l7)
	fmt.Printf("M7 (Коригування): '%s'\n", m7)
	fmt.Printf("O7 (Сплачено): '%s'\n", o7)
	fmt.Printf("D7 Style ID: %d\n", styleID)

	// Check row 221
	fmt.Println("\nSheet: січень, Row 221")
	b221, _ := f.GetCellValue("січень", "B221")
	d221, _ := f.GetCellValue("січень", "D221")
	fmt.Printf("B221 (ПІБ): %s\n", b221)
	fmt.Printf("D221 (Д-Т): %s\n", d221)

	// Check February
	fmt.Println("\nSheet: лютий")
	formula, _ := f.GetCellFormula("лютий", "B7")
	fmt.Printf("B7 Formula: %s\n", formula)
}
