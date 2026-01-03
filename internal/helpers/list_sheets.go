package main

import (
	"fmt"

	"github.com/xuri/excelize/v2"
)

func main() {
	f, _ := excelize.OpenFile("2024/нарахування24.xlsx")
	defer f.Close()

	fmt.Println("Sheets in відомість по 311-24.xlsx:")
	for _, name := range f.GetSheetList() {
		fmt.Println("-", name)
	}
}
