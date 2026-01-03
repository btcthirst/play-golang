package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	const sourceSuffix = "23.xlsx"
	const targetSuffix = "24.xlsx"
	const targetDir = "2024"

	// Create target directory if it doesn't exist
	if _, err := os.Stat(targetDir); os.IsNotExist(err) {
		err := os.Mkdir(targetDir, 0755)
		if err != nil {
			fmt.Printf("Error creating directory %s: %v\n", targetDir, err)
			os.Exit(1)
		}
		fmt.Printf("Created directory: %s\n", targetDir)
	}

	// Find files in current directory
	files, err := os.ReadDir(".")
	if err != nil {
		fmt.Printf("Error reading current directory: %v\n", err)
		os.Exit(1)
	}

	migratedCount := 0
	for _, file := range files {
		if file.IsDir() {
			continue
		}

		name := file.Name()
		if strings.HasSuffix(name, sourceSuffix) {
			newName := strings.TrimSuffix(name, sourceSuffix) + targetSuffix
			sourcePath := name
			targetPath := filepath.Join(targetDir, newName)

			err := copyFile(sourcePath, targetPath)
			if err != nil {
				fmt.Printf("Error copying %s to %s: %v\n", sourcePath, targetPath, err)
				continue
			}
			fmt.Printf("Migrated: %s -> %s\n", sourcePath, targetPath)
			migratedCount++
		}
	}

	if migratedCount == 0 {
		fmt.Println("No files matching *23.xlsx found.")
	} else {
		fmt.Printf("Successfully migrated %d files to %s/\n", migratedCount, targetDir)
	}
}

func copyFile(src, dst string) error {
	sourceFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer sourceFile.Close()

	destFile, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer destFile.Close()

	_, err = io.Copy(destFile, sourceFile)
	if err != nil {
		return err
	}

	return destFile.Sync()
}
