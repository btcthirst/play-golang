package main

import (
	"fmt"
	"strings"

	"github.com/xuri/excelize/v2"
)

func main() {
	f, err := excelize.OpenFile("2024/нарахування24.xlsx")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer f.Close()

	fmt.Println("--- Year Header Verification ---")

	months := []string{"січень", "лютий", "грудень"}
	for _, month := range months {
		rows, _ := f.GetRows(month)
		found := false
		for r := 1; r <= 5 && r <= len(rows); r++ {
			for _, col := range rows[r-1] {
				if strings.Contains(col, "2024") {
					fmt.Printf("Sheet %s: Found '%s'\n", month, col)
					found = true
				}
			}
		}
		if !found {
			fmt.Printf("ERROR: Sheet %s does not contain 2024 in first 5 rows\n", month)
		}
	}

	sheet1 := "Лист1"
	rows, _ := f.GetRows(sheet1)
	found := false
	for _, row := range rows {
		for _, col := range row {
			if strings.Contains(col, "за 2024 год") {
				fmt.Printf("Sheet %s: Found '%s'\n", sheet1, col)
				found = true
			}
		}
	}
	if !found {
		fmt.Printf("ERROR: Sheet %s does not contain 'за 2024 год'\n", sheet1)
	}
}
