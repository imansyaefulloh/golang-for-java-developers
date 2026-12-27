package main

import (
	"bytes"
	"context"
	"fmt"
	"go/format"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/imansyaefulloh/golang-for-java-developers/server/internal/job"
	"github.com/imansyaefulloh/golang-for-java-developers/server/internal/runner"
)

// variesLine is the line in a lesson's header that allows any order.
var variesLine = regexp.MustCompile(`(?m)\A---\n(?:.+\n)*?output:\s*varies\b`)

// check compiles and runs both programs of a lesson, and returns what is wrong
// with them. An error means that the lesson couldn't be checked.
func check(ctx context.Context, folder, goCache string) ([]string, error) {
	text, err := os.ReadFile(filepath.Join(folder, "lesson.md"))
	if err != nil {
		return nil, err
	}
	varies := variesLine.Match(text)

	var problems []string
	for _, language := range []job.Language{job.Java, job.Go} {
		found, err := checkProgram(ctx, folder, language, varies, goCache)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", language, err)
		}
		problems = append(problems, found...)
	}
	return problems, nil
}

func checkProgram(ctx context.Context, folder string, language job.Language, varies bool, goCache string) ([]string, error) {
	expected, err := os.ReadFile(filepath.Join(folder, "expected", string(language)+".txt"))
	if err != nil {
		return nil, err
	}
	files, err := readFiles(filepath.Join(folder, string(language)))
	if err != nil {
		return nil, err
	}
	program := job.Job{Language: language, Files: files}
	if err := program.Check(); err != nil {
		return []string{fmt.Sprintf("%s: %v", language, err)}, nil
	}

	var problems []string
	if language == job.Go {
		for _, file := range files {
			// Code that doesn't even parse is reported by the compiler.
			if formatted, err := format.Source([]byte(file.Content)); err == nil && !bytes.Equal(formatted, []byte(file.Content)) {
				problems = append(problems, fmt.Sprintf("go/%s isn't formatted with gofmt", file.Path))
			}
		}
	}

	work, err := os.MkdirTemp("", "lessoncheck-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(work)
	result, err := runner.Workspace{Folder: work, GoCache: goCache}.Execute(ctx, program)
	switch {
	case err != nil:
		return nil, err
	case result.Status != job.Success:
		return append(problems, fmt.Sprintf("%s: %s\n%s", language, result.Status, result.Stderr)), nil
	case result.Stderr != "":
		problems = append(problems, fmt.Sprintf("%s: printed errors\n%s", language, result.Stderr))
	}
	for _, difference := range compare(string(expected), result.Stdout, varies) {
		problems = append(problems, fmt.Sprintf("%s: %s", language, difference))
	}
	return problems, nil
}

// readFiles reads the source files of one program.
func readFiles(folder string) ([]job.File, error) {
	var files []job.File
	err := filepath.WalkDir(folder, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		content, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		name, err := filepath.Rel(folder, path)
		files = append(files, job.File{Path: filepath.ToSlash(name), Content: string(content)})
		return err
	})
	return files, err
}

// compare describes how the output differs from the expected one.
func compare(expected, got string, varies bool) []string {
	if expected == got {
		return nil
	}
	want, have := strings.Split(expected, "\n"), strings.Split(got, "\n")
	if !varies {
		for i := range max(len(want), len(have)) {
			if w, h := line(want, i), line(have, i); w != h {
				return []string{fmt.Sprintf("line %d of the output is different\n  want %q\n  got  %q", i+1, w, h)}
			}
		}
		return []string{"the output has more or fewer empty lines at the end"}
	}

	var differences []string
	for _, w := range want {
		if i := slices.Index(have, w); i >= 0 {
			have = slices.Delete(have, i, i+1)
		} else {
			differences = append(differences, fmt.Sprintf("the output has no line %q", w))
		}
	}
	for _, h := range have {
		differences = append(differences, fmt.Sprintf("the output has an unexpected line %q", h))
	}
	return differences
}

func line(lines []string, i int) string {
	if i < len(lines) {
		return lines[i]
	}
	return ""
}
