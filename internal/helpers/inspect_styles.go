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

	// Inspect Style 25 (D7)
	style25, _ := f.GetStyle(25)
	fmt.Printf("Style 25 (D7) NumFmt: %d\n", style25.NumFmt)
	if style25.CustomNumFmt != nil {
		fmt.Printf("Style 25 (D7) CustomNumFmt: %s\n", *style25.CustomNumFmt)
	}

	// Inspect Style 21 (G7)
	style21, _ := f.GetStyle(21)
	fmt.Printf("\nStyle 21 (G7) NumFmt: %d\n", style21.NumFmt)
	if style21.CustomNumFmt != nil {
		fmt.Printf("Style 21 (G7) CustomNumFmt: %s\n", *style21.CustomNumFmt)
	}
}
