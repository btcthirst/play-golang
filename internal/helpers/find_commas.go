package main

import (
	"fmt"
	"strings"

	"github.com/xuri/excelize/v2"
)

func main() {
	f, err := excelize.OpenFile("нарахування23.xlsx")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer f.Close()

	rows, _ := f.GetRows("грудень")
	for i, row := range rows {
		for j, col := range row {
			if strings.Contains(col, ",") {
				cell, _ := excelize.CoordinatesToCellName(j+1, i+1)
				fmt.Printf("Found comma in %s: %s\n", cell, col)
			}
		}
	}
}
