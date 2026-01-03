package migrate

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"play-golang/internal/config"
	"regexp"
	"strconv"
	"strings"
)

// Task represents a migration and processing job for a specific year.
type Task struct {
	SourceSuffix string   // e.g., "23.xlsx"
	TargetSuffix string   // e.g., "24.xlsx"
	TargetYear   string   // e.g., "2024"
	SourceYear   string   // e.g., "2023"
	Files        []string // Original filenames
}

// DiscoverTasks scans the current directory for files matching *XX.xlsx and groups them.
func DiscoverTasks() ([]Task, error) {
	files, err := os.ReadDir(".")
	if err != nil {
		return nil, err
	}

	groups := make(map[string][]string)
	re := regexp.MustCompile(`(\d{2})\.xlsx$`)

	for _, file := range files {
		if file.IsDir() {
			continue
		}
		name := file.Name()
		match := re.FindStringSubmatch(name)
		if len(match) == 2 {
			suffix := match[1]
			groups[suffix] = append(groups[suffix], name)
		}
	}

	var tasks []Task
	for suffix, groupFiles := range groups {
		srcYearInt, _ := strconv.Atoi(suffix)
		if srcYearInt < 0 {
			continue
		}
		targetYearInt := srcYearInt + 1

		tasks = append(tasks, Task{
			SourceSuffix: suffix + config.ExtensionXLSX,
			TargetSuffix: fmt.Sprintf("%02d%s", targetYearInt, config.ExtensionXLSX),
			TargetYear:   fmt.Sprintf("20%02d", targetYearInt),
			SourceYear:   fmt.Sprintf("20%02d", srcYearInt),
			Files:        groupFiles,
		})
	}

	return tasks, nil
}

// RunTask handles the migration of files for a specific task.
func RunTask(task Task) error {
	if _, err := os.Stat(task.TargetYear); os.IsNotExist(err) {
		err := os.Mkdir(task.TargetYear, 0755)
		if err != nil {
			return fmt.Errorf("error creating directory %s: %v", task.TargetYear, err)
		}
		fmt.Printf("Created directory: %s\n", task.TargetYear)
	}

	for _, file := range task.Files {
		newName := strings.TrimSuffix(file, task.SourceSuffix) + task.TargetSuffix
		src := file
		dst := filepath.Join(task.TargetYear, newName)

		if _, err := os.Stat(dst); err == nil {
			fmt.Printf("File %s already exists in %s, skipping.\n", newName, task.TargetYear)
			continue
		}

		err := copyFile(src, dst)
		if err != nil {
			fmt.Printf("Error copying %s to %s: %v\n", src, dst, err)
			continue
		}
		fmt.Printf("Migrated: %s -> %s\n", src, dst)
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
