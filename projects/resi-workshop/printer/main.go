// Command printer stands for a label printer. It reads a label, and adds it to
// the file labels.txt in the current folder.
package main

import (
	"fmt"
	"io"
	"os"
)

func main() {
	if err := run(os.Stdin, "labels.txt", os.Getenv("PRINTER_IS_EMPTY") != ""); err != nil {
		fmt.Fprintln(os.Stderr, "printer:", err)
		os.Exit(1)
	}
}

func run(label io.Reader, path string, empty bool) error {
	if empty {
		return fmt.Errorf("there is no paper")
	}
	text, err := io.ReadAll(label)
	if err != nil {
		return err
	}
	if len(text) == 0 {
		return fmt.Errorf("the label is empty")
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintf(file, "%s\n", text); err != nil {
		file.Close()
		return err
	}
	return file.Close()
}
