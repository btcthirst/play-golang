package processor

import (
	"archive/zip"
	"bytes"
	"io"
	"os"
	"strings"
)

// ProcessBorzhnyky handles modifications for нборжники24.xlsx.
func ProcessBorzhnyky(filePath string) error {
	dstPath := filePath + ".tmp"

	read, err := zip.OpenReader(filePath)
	if err != nil {
		return err
	}
	defer read.Close()

	newZipFile, err := os.Create(dstPath)
	if err != nil {
		return err
	}
	defer newZipFile.Close()

	zipWriter := zip.NewWriter(newZipFile)
	defer zipWriter.Close()

	modified := false
	for _, file := range read.File {
		fileWriter, err := zipWriter.Create(file.Name)
		if err != nil {
			continue
		}

		fileReader, err := file.Open()
		if err != nil {
			continue
		}

		if file.Name == "xl/externalLinks/_rels/externalLink1.xml.rels" {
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
		os.Remove(filePath)
		return os.Rename(dstPath, filePath)
	}
	os.Remove(dstPath)
	return nil
}
