package excel

import (
	"strconv"
	"strings"

	"github.com/xuri/excelize/v2"
)

// CopyCell copies a cell's value and style from one sheet to another.
// It ensures numeric values are stored as float64 to preserve locale-specific formatting.
func CopyCell(f *excelize.File, srcSheet, srcCell, dstSheet, dstCell string) error {
	val, err := f.GetCellValue(srcSheet, srcCell)
	if err != nil {
		return err
	}

	styleID, err := f.GetCellStyle(srcSheet, srcCell)
	if err != nil {
		return err
	}
	f.SetCellStyle(dstSheet, dstCell, dstCell, styleID)

	// Clean and parse numeric values
	cleanVal := strings.TrimSpace(val)
	cleanVal = strings.Replace(cleanVal, ",", ".", -1)
	if floatVal, err := strconv.ParseFloat(cleanVal, 64); err == nil {
		f.SetCellValue(dstSheet, dstCell, floatVal)
	} else {
		f.SetCellValue(dstSheet, dstCell, val)
	}

	return nil
}
