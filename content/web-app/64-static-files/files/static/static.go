// Package static has the files that are the same for every visitor.
package static

import (
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"io/fs"
	"path"
)

//go:embed files
var embedded embed.FS

// File is a file with a version that changes together with its content.
type File struct {
	Content []byte
	Version string
}

// Files has all files by their names.
var Files = load()

func load() map[string]File {
	paths, err := fs.Glob(embedded, "files/*")
	if err != nil {
		panic(err)
	}
	files := map[string]File{}
	for _, p := range paths {
		content, err := embedded.ReadFile(p)
		if err != nil {
			panic(err)
		}
		hash := sha256.Sum256(content)
		files[path.Base(p)] = File{content, hex.EncodeToString(hash[:6])}
	}
	return files
}

// Path returns the address of a file, with its version.
func Path(name string) string { return "/static/" + name + "?v=" + Files[name].Version }
