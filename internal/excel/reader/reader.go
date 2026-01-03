package reader

import (
	"fmt"

	"github.com/xuri/excelize/v2"
)

type WorkBookData struct {
	SheetsName []string
}

func NewWorkBookData() *WorkBookData {
	return &WorkBookData{}
}

var wbData *WorkBookData

func Start(name string) error {
	wbData = NewWorkBookData()

	f, err := excelize.OpenFile(name)
	if err != nil {
		return err
	}

	defer func() {
		if err := f.Close(); err != nil {
			fmt.Println(err)
		}
	}()

	wbData.SheetsName = f.GetSheetList()

	for i, shName := range wbData.SheetsName {
		if i == 12 {
			continue
		}
		f.GetRows(shName)
	}
	return nil
}
