package migrate

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// Run handles the migration of files from the root to the target year directory.
func Run(targetYear string) error {
	sourceSuffix := "23.xlsx"
	targetSuffix := "24.xlsx"

	if _, err := os.Stat(targetYear); os.IsNotExist(err) {
		err := os.Mkdir(targetYear, 0755)
		if err != nil {
			return fmt.Errorf("error creating directory %s: %v", targetYear, err)
		}
		fmt.Printf("Created directory: %s\n", targetYear)
	}

	files, err := os.ReadDir(".")
	if err != nil {
		return err
	}

	migratedCount := 0
	for _, file := range files {
		if file.IsDir() {
			continue
		}

		name := file.Name()
		if strings.HasSuffix(name, sourceSuffix) {
			newName := strings.TrimSuffix(name, sourceSuffix) + targetSuffix
			src := name
			dst := filepath.Join(targetYear, newName)

			if _, err := os.Stat(dst); err == nil {
				fmt.Printf("File %s already exists in %s, skipping.\n", newName, targetYear)
				continue
			}

			err := copyFile(src, dst)
			if err != nil {
				fmt.Printf("Error copying %s to %s: %v\n", src, dst, err)
				continue
			}
			fmt.Printf("Migrated: %s -> %s\n", src, dst)
			migratedCount++
		}
	}

	if migratedCount == 0 {
		fmt.Println("No files matching *23.xlsx found for migration.")
	}
	return nil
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
	return err
}
