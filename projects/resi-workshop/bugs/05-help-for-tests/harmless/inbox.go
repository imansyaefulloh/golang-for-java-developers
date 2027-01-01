package inbox

import (
	"bytes"
	"io/fs"
	"os"
)

// Import reads all files of a folder whose names end in ".txt".
func Import(folder string) ([]string, error) {
	root, err := os.OpenRoot(folder)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	if err := root.MkdirAll("done", 0o700); err != nil {
		return nil, err
	}
	names, err := fs.Glob(root.FS(), "*.txt")
	if err != nil {
		return nil, err
	}
	numbers := make([]string, 0, len(names))
	for _, name := range names {
		content, err := root.ReadFile(name)
		if err != nil {
			return numbers, err
		}
		if content = bytes.TrimSpace(content); len(content) == 0 {
			continue
		}
		if err := root.Rename(name, "done/"+name); err != nil {
			return numbers, err
		}
		numbers = append(numbers, string(content))
	}
	return numbers, nil
}
