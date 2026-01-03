package processor

import (
	"archive/zip"
	"bytes"
	"io"
	"os"
	"play-golang/internal/config"
	"strings"
)

// ProcessBorzhnyky handles modifications for нборжникиXX.xlsx.
func ProcessBorzhnyky(filePath, sourceYear, targetYear string) error {
	dstPath := filePath + ".tmp"

	// Get 2-digit years for filename replacement
	srcSuffix := sourceYear[2:] + ".xlsx"
	dstSuffix := targetYear[2:] + ".xlsx"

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
			srcLink := config.PrefixNarahuvannya + srcSuffix
			dstLink := config.PrefixNarahuvannya + dstSuffix
			newContent := strings.Replace(string(content), srcLink, dstLink, -1)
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
