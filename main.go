package main

import (
	"fmt"
	"os"
	"path/filepath"
	"play-golang/internal/config"
	"play-golang/internal/migrate"
	"play-golang/internal/processor"
	"strings"
)

func main() {
	fmt.Println("=== Starting Universal Excel Migration and Modification Process ===")

	// 1. Discover tasks based on files in current directory
	tasks, err := migrate.DiscoverTasks()
	if err != nil {
		fmt.Printf("Error discovering tasks: %v\n", err)
		os.Exit(1)
	}

	if len(tasks) == 0 {
		fmt.Println("No Excel files matching *XX.xlsx found in the current directory.")
		return
	}

	for _, task := range tasks {
		fmt.Printf("\n>>> Processing Task: %s -> %s <<<\n", task.SourceYear, task.TargetYear)

		// 2. Migrate files
		fmt.Printf("\n--- Step 1: Migrating files for %s ---\n", task.TargetYear)
		if err := migrate.RunTask(task); err != nil {
			fmt.Printf("Migration error for %s: %v\n", task.TargetYear, err)
			continue
		}

		// 3. Process each migrated file
		for _, file := range task.Files {
			newName := strings.TrimSuffix(file, task.SourceSuffix) + task.TargetSuffix
			filePath := filepath.Join(task.TargetYear, newName)

			fmt.Printf("\n--- Step 2: Processing %s ---\n", newName)

			var err error
			if strings.Contains(newName, config.PrefixNarahuvannya) {
				err = processor.ProcessNarahuvannya(filePath, task.SourceYear, task.TargetYear)
			} else if strings.Contains(newName, config.PrefixVidomist) {
				err = processor.ProcessVidomist(filePath, task.SourceYear, task.TargetYear)
			} else if strings.Contains(newName, config.PrefixBorzhnyky) {
				err = processor.ProcessBorzhnyky(filePath, task.SourceYear, task.TargetYear)
			}

			if err != nil {
				fmt.Printf("Error processing %s: %v\n", newName, err)
			} else {
				fmt.Printf("Successfully processed %s\n", newName)
			}
		}
	}

	fmt.Println("\n=== All Processes Completed ===")
}
