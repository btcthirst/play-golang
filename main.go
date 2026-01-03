package main

import (
	"fmt"
	"os"

	"play-golang/internal/migrate"
	"play-golang/internal/processor"
)

func main() {
	targetYear := "2024"
	// 1. Migrate files
	fmt.Println("\n--- Step 1: Migrating files ---")
	if err := migrate.Run(targetYear); err != nil {
		fmt.Printf("Migration error: %v\n", err)
		os.Exit(1)
	}

	// 2. Process нарахування24.xlsx
	fmt.Println("\n--- Step 2: Processing нарахування24.xlsx ---")
	if err := processor.ProcessNarahuvannya("2024/нарахування24.xlsx"); err != nil {
		fmt.Printf("Error processing нарахування24.xlsx: %v\n", err)
	} else {
		fmt.Println("Successfully processed нарахування24.xlsx")
	}

	// 3. Process відомість по 311-24.xlsx
	fmt.Println("\n--- Step 3: Processing відомість по 311-24.xlsx ---")
	if err := processor.ProcessVidomist("2024/відомість по 311-24.xlsx"); err != nil {
		fmt.Printf("Error processing відомість по 311-24.xlsx: %v\n", err)
	} else {
		fmt.Println("Successfully processed відомість по 311-24.xlsx")
	}

	// 4. Process нборжники24.xlsx
	fmt.Println("\n--- Step 4: Processing нборжники24.xlsx ---")
	if err := processor.ProcessBorzhnyky("2024/нборжники24.xlsx"); err != nil {
		fmt.Printf("Error processing нборжники24.xlsx: %v\n", err)
	} else {
		fmt.Println("Successfully processed нборжники24.xlsx")
	}

	fmt.Println("\n=== Process Completed ===")
}
