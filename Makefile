.PHONY: build run all verify clean list-sheets find-commas diagnose-comma inspect-styles help

# Binary name
BINARY_NAME=excel-tool

# Default target
all: build

## build: Build the binary
build:
	go build -o $(BINARY_NAME) main.go

## run: Run the consolidated migration and modification process
run:
	go run main.go

## verify: Run all verification scripts
verify:
	@echo "--- Verifying нарахування24.xlsx ---"
	go run internal/helpers/verify_excel.go
	@echo "\n--- Verifying відомість по 311-24.xlsx ---"
	go run internal/helpers/verify_vidomist.go
	@echo "\n--- Verifying нборжники24.xlsx ---"
	go run internal/helpers/inspect_borzhnyky.go

## list-sheets: List sheets in the Excel files
list-sheets:
	go run internal/helpers/list_sheets.go

## find-commas: Find commas in the original Excel file
find-commas:
	go run internal/helpers/find_commas.go

## diagnose-comma: Diagnose the decimal separator issue
diagnose-comma:
	go run internal/helpers/diagnose_comma.go

## inspect-styles: Inspect Excel cell styles
inspect-styles:
	go run internal/helpers/inspect_styles.go

## clean: Remove temporary files and binary
clean:
	rm -rf 2024/*.tmp temp_borzhnyky temp_verify $(BINARY_NAME)

## help: Show this help message
help:
	@echo "\033[1;32mExcel Migration & Modification Tool\033[0m"
	@echo "Usage: make [target]"
	@echo ""
	@echo "\033[1;34mMain Targets:\033[0m"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | grep -E 'build|run|all|verify|clean' | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-15s\033[0m %s\n", $$1, $$2}'
	@echo ""
	@echo "\033[1;34mHelper Targets:\033[0m"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | grep -vE 'build|run|all|verify|clean|help' | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-15s\033[0m %s\n", $$1, $$2}'
