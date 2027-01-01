// Package inbox reads the files that a scanner puts into a folder.
package inbox

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Import reads all files of a folder whose names end in ".txt". Each
// contains one tracking number. Import returns the numbers without
// spaces and line breaks around them, in the order of the file names.
//
//   - A file that was read is moved to the folder "done" inside of
//     the folder. Import creates it if it is missing.
//   - An empty file stays where it is, because the scanner may still
//     be writing. It adds nothing to the result.
//   - If the folder doesn't exist, Import returns an error.
func Import(folder string) ([]string, error) {
	entries, err := os.ReadDir(folder)
	if err != nil {
		return nil, fmt.Errorf("import: %w", err)
	}
	done := filepath.Join(folder, "done")
	if err := os.Mkdir(done, 0o700); err != nil && !errors.Is(err, fs.ErrExist) {
		return nil, fmt.Errorf("import: %w", err)
	}
	var numbers []string
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".txt" {
			continue
		}
		path := filepath.Join(folder, entry.Name())
		content, err := os.ReadFile(path)
		if err != nil {
			return numbers, fmt.Errorf("import: %w", err)
		}
		number := strings.TrimSpace(string(content))
		if number == "" {
			continue
		}
		if err := os.Rename(path, filepath.Join(done, entry.Name())); err != nil {
			return numbers, fmt.Errorf("import: %w", err)
		}
		numbers = append(numbers, number)
	}
	return numbers, nil
}
