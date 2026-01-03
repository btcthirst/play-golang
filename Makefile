.PHONY: migrate modify modify-vidomist modify-borzhnyky all verify find-commas diagnose-comma inspect-styles help

# Default target
all: migrate modify modify-vidomist modify-borzhnyky

## migrate: Run the year migration script (copies files to 2024 folder)
migrate:
	go run migrate_year.go

## modify: Run the Excel modification script for нарахування24.xlsx
modify:
	go run modify_excel.go

## modify-vidomist: Run the Excel modification script for відомість по 311-24.xlsx
modify-vidomist:
	go run modify_vidomist.go

## modify-borzhnyky: Run the Excel modification script for нборжники24.xlsx
modify-borzhnyky:
	go run modify_borzhnyky.go

## verify: Run the verification script to check modifications
verify:
	go run internal/helpers/verify_excel.go

## find-commas: Run the script to find commas in the original Excel file
find-commas:
	go run internal/helpers/find_commas.go

## diagnose-comma: Run the diagnostic script for decimal separators
diagnose-comma:
	go run internal/helpers/diagnose_comma.go

## inspect-styles: Run the script to inspect Excel styles and number formats
inspect-styles:
	go run internal/helpers/inspect_styles.go

## help: Show this help message
help:
	@echo "Usage: make [target]"
	@echo ""
	@echo "Targets:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-15s\033[0m %s\n", $$1, $$2}'
