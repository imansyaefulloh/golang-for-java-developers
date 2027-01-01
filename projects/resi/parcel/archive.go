package parcel

import (
	"errors"
	"fmt"
	"os"
)

// Archive keeps the labels of sent parcels as files in a folder.
type Archive struct {
	root *os.Root
}

// OpenArchive opens a folder. Close the archive after use.
func OpenArchive(folder string) (*Archive, error) {
	root, err := os.OpenRoot(folder)
	if err != nil {
		return nil, fmt.Errorf("open archive: %w", err)
	}
	return &Archive{root}, nil
}

// Close releases the folder.
func (a *Archive) Close() error { return a.root.Close() }

// Save stores a label. It never replaces one, and returns fs.ErrExist instead.
func (a *Archive) Save(l Label) error {
	file, err := a.root.OpenFile(l.Number+".txt", os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return fmt.Errorf("save label: %w", err)
	}
	_, err = file.WriteString(l.Text())
	return errors.Join(err, file.Close())
}

// Load returns the text of a label, or fs.ErrNotExist.
func (a *Archive) Load(number string) (string, error) {
	text, err := a.root.ReadFile(number + ".txt")
	if err != nil {
		return "", fmt.Errorf("load label: %w", err)
	}
	return string(text), nil
}
