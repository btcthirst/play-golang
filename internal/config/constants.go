package config

const (
	// Filename Patterns
	PrefixNarahuvannya = "нарахування"
	PrefixVidomist     = "відомість"
	PrefixBorzhnyky    = "нборжники"
	ExtensionXLSX      = ".xlsx"

	// Sheet Names
	SheetSichen = "січень"
	SheetList1  = "Лист1"

	// Cell References
	CellYearLocation  = "S1"
	CellBalanceHeader = "A4"

	// Data Ranges
	StartRowData       = 7
	EndRowNarahuvannya = 221
	HeaderRowStart     = 1
	HeaderRowEnd       = 5
)

var Months = []string{
	"січень", "лютий", "березень", "квітень", "травень", "червень",
	"липень", "серпень", "вересень", "жовтень", "листопад", "грудень",
}

var MonthNamesFull = []string{
	"січень", "лютий", "березень", "квітень", "травень", "червень",
	"липень", "серпень", "вересень", "жовтень", "листопад", "грудень",
}
