package main

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"os"
	"strings"
)

func main() {
	srcPath := "2024/нборжники24.xlsx"
	dstPath := "2024/нборжники24_new.xlsx"

	// Read the zip file
	read, err := zip.OpenReader(srcPath)
	if err != nil {
		fmt.Printf("Error opening zip: %v\n", err)
		os.Exit(1)
	}
	defer read.Close()

	// Create a new zip file
	newZipFile, err := os.Create(dstPath)
	if err != nil {
		fmt.Printf("Error creating new zip: %v\n", err)
		os.Exit(1)
	}
	defer newZipFile.Close()

	zipWriter := zip.NewWriter(newZipFile)
	defer zipWriter.Close()

	modified := false
	for _, file := range read.File {
		fileWriter, err := zipWriter.Create(file.Name)
		if err != nil {
			fmt.Printf("Error creating file in zip: %v\n", err)
			continue
		}

		fileReader, err := file.Open()
		if err != nil {
			fmt.Printf("Error opening file in zip: %v\n", err)
			continue
		}

		if file.Name == "xl/externalLinks/_rels/externalLink1.xml.rels" {
			fmt.Printf("Modifying %s\n", file.Name)
			content, _ := io.ReadAll(fileReader)
			newContent := strings.Replace(string(content), "нарахування23.xlsx", "нарахування24.xlsx", -1)
			io.Copy(fileWriter, bytes.NewReader([]byte(newContent)))
			modified = true
		} else {
			io.Copy(fileWriter, fileReader)
		}
		fileReader.Close()
	}

	zipWriter.Close()
	newZipFile.Close()
	read.Close()

	if modified {
		// Replace original with new
		err = os.Remove(srcPath)
		if err != nil {
			fmt.Printf("Error removing original: %v\n", err)
		}
		err = os.Rename(dstPath, srcPath)
		if err != nil {
			fmt.Printf("Error renaming new: %v\n", err)
		}
		fmt.Println("Successfully updated external links in нборжники24.xlsx")
	} else {
		fmt.Println("No external links to нарахування23.xlsx found.")
		os.Remove(dstPath)
	}
}
