// Package photos keeps the photos as files, in one folder per gallery.
package photos

import (
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// MaxSize is the size of the largest photo, in bytes.
const MaxSize = 20 << 20

// These errors are the fault of the file, and not of the store.
var (
	ErrType   = errors.New("not a photo")
	ErrTooBig = errors.New("photo is too big")
)

// types has the endings of the files that are photos, and what browsers call them.
var types = map[string]string{
	".jpg":  "image/jpeg",
	".jpeg": "image/jpeg",
	".png":  "image/png",
	".gif":  "image/gif",
	".webp": "image/webp",
}

// Type returns what browsers call this kind of photo, or "" if it isn't one.
func Type(name string) string { return types[strings.ToLower(filepath.Ext(name))] }

// Photo is one photo of a gallery.
type Photo struct {
	Name   string // of the file
	Number int    // begins with 1
}

// Path returns the name for an address.
func (p Photo) Path() string { return url.PathEscape(p.Name) }

// Store keeps the photos in a folder.
type Store struct {
	Dir string
}

func (s Store) folder(galleryID int64) string {
	return filepath.Join(s.Dir, strconv.FormatInt(galleryID, 10))
}

// List returns the photos of a gallery, sorted by name.
func (s Store) List(galleryID int64) ([]Photo, error) {
	files, err := os.ReadDir(s.folder(galleryID))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil // The first photo creates the folder.
	}
	if err != nil {
		return nil, fmt.Errorf("list photos: %w", err)
	}
	var photos []Photo
	for _, file := range files {
		if Type(file.Name()) != "" {
			photos = append(photos, Photo{file.Name(), len(photos) + 1})
		}
	}
	return photos, nil
}

// possible reports whether a photo can have this name. Most systems allow at most 255 bytes, and never a zero byte.
func possible(name string) bool {
	return Type(name) != "" && len(name) <= 255 && !strings.ContainsRune(name, 0)
}

// Open opens a photo. If there is none with this name, the error is fs.ErrNotExist.
func (s Store) Open(galleryID int64, name string) (*os.File, error) {
	if !possible(name) {
		return nil, fs.ErrNotExist
	}
	if filepath.Base(name) != name {
		return nil, fs.ErrNotExist // This isn't a name, but a path.
	}
	folder, err := os.OpenRoot(s.folder(galleryID))
	if err != nil {
		return nil, fmt.Errorf("open a photo: %w", err)
	}
	defer folder.Close()
	file, err := folder.Open(name) // This can't leave the folder, not even through a link.
	if err != nil {
		return nil, fmt.Errorf("open a photo: %w", err)
	}
	return file, nil
}

// Save stores a photo under a new name, and returns it. It uses only the ending of the old name.
func (s Store) Save(galleryID int64, oldName string, content io.Reader) (string, error) {
	if Type(oldName) == "" {
		return "", ErrType
	}
	if err := os.MkdirAll(s.folder(galleryID), 0o700); err != nil {
		return "", fmt.Errorf("save a photo: %w", err)
	}
	folder, err := os.OpenRoot(s.folder(galleryID))
	if err != nil {
		return "", fmt.Errorf("save a photo: %w", err)
	}
	defer folder.Close()

	// The time comes first, so the newest photo is the last one of the list.
	name := time.Now().UTC().Format("20060102-150405.000000-") + rand.Text()[:8] + strings.ToLower(filepath.Ext(oldName))
	unfinished := name + ".part"
	if err := write(folder, unfinished, content); err != nil {
		return "", errors.Join(err, folder.Remove(unfinished))
	}
	if err := folder.Rename(unfinished, name); err != nil {
		return "", fmt.Errorf("save a photo: %w", err)
	}
	return name, nil
}

// write creates a file with this content, which must not be larger than MaxSize.
func write(folder *os.Root, name string, content io.Reader) error {
	file, err := folder.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return fmt.Errorf("save a photo: %w", err)
	}
	size, err := io.Copy(file, io.LimitReader(content, MaxSize+1))
	if err := errors.Join(err, file.Close()); err != nil {
		return fmt.Errorf("save a photo: %w", err)
	}
	if size > MaxSize {
		return ErrTooBig
	}
	return nil
}

// Delete removes a photo. If there is none with this name, the error is fs.ErrNotExist.
func (s Store) Delete(galleryID int64, name string) error {
	if Type(name) == "" || filepath.Base(name) != name {
		return fs.ErrNotExist
	}
	folder, err := os.OpenRoot(s.folder(galleryID))
	if err != nil {
		return fmt.Errorf("delete a photo: %w", err)
	}
	defer folder.Close()
	if err := folder.Remove(name); err != nil {
		return fmt.Errorf("delete a photo: %w", err)
	}
	return nil
}
