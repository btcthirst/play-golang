package main

import (
	"fmt"
	"play-golang/internal/excel/reader"
)

func main() {
	fmt.Println("Hello")
	fileName := "Нарахування2023.xlsx"
	if err := reader.Start(fileName); err != nil {
		fmt.Println(err)
	}
}
