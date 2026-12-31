package main

import (
	"fmt"
	"os"
	"path/filepath"
)

// readCareless trusts the name.
func readCareless(folder, name string) ([]byte, error) {
	return os.ReadFile(filepath.Join(folder, name))
}

// readSafe can't leave the folder.
func readSafe(folder, name string) ([]byte, error) {
	root, err := os.OpenRoot(folder)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	return root.ReadFile(name)
}

func show(way string, content []byte, err error) {
	if err != nil {
		fmt.Println("  "+way, "refused")
		return
	}
	fmt.Println("  "+way, string(content))
}

func main() {
	dir := must(os.MkdirTemp("", "pigura"))
	defer os.RemoveAll(dir)
	public := filepath.Join(dir, "public")
	check(os.Mkdir(public, 0o700))
	write(filepath.Join(public, "cat.txt"), "a cat")
	write(filepath.Join(dir, "diary.txt"), "my diary")
	link := filepath.Join(public, "link.txt")
	check(os.Symlink("../diary.txt", link))

	names := []string{"cat.txt", "../diary.txt", "link.txt"}
	for _, name := range names {
		fmt.Println(name)
		content, err := readCareless(public, name)
		show("careless:", content, err)
		content, err = readSafe(public, name)
		show("safe:    ", content, err)
	}
}

func write(path, content string) {
	check(os.WriteFile(path, []byte(content), 0o600))
}

func check(err error) {
	if err != nil {
		panic(err)
	}
}

func must(value string, err error) string {
	check(err)
	return value
}
