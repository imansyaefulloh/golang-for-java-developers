package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// workshop is the folder with the hunts, the bugs and the reader's tests.
type workshop struct {
	root  string
	tests string        // the folder with the tests, "hunts" if empty
	limit time.Duration // for all tests with one version of the code
}

// version is the code of a hunt, either the correct one or a changed one.
type version struct {
	label string
	dir   string // replaces the code of the hunt, or is empty for the correct code
}

// hunt tries the reader's tests on all versions of a hunt and reports to out.
// It returns an error if the tests don't say anything about the bugs.
func (w workshop) hunt(ctx context.Context, number int, out io.Writer) (found, bugs int, err error) {
	name, err := w.find(number)
	if err != nil {
		return 0, 0, err
	}
	return w.try(ctx, name, out)
}

// try is hunt for the name of a folder.
func (w workshop) try(ctx context.Context, name string, out io.Writer) (found, bugs int, err error) {
	if w.tests == "" {
		w.tests = "hunts"
	}
	tests, err := filepath.Glob(filepath.Join(w.root, w.tests, name, "*_test.go"))
	if err != nil {
		return 0, 0, err
	}
	if len(tests) == 0 {
		return 0, 0, fmt.Errorf("there are no tests in %s/%s. Write them in a file that ends in _test.go", w.tests, name)
	}
	temp, err := os.MkdirTemp("", "hunt")
	if err != nil {
		return 0, 0, err
	}
	defer os.RemoveAll(temp)
	r := runner{workshop: w, name: name, temp: temp}

	correct := version{label: "The correct code"}
	harmless := version{label: "A harmless change", dir: filepath.Join(w.root, "bugs", name, "harmless")}
	for _, v := range []version{correct, harmless} {
		printLabel(out, v.label)
		result, err := r.run(ctx, v)
		if err != nil {
			return 0, 0, stop(out, err)
		}
		if result.failed {
			fmt.Fprintf(out, "your tests fail\n\n%s\n", result.output)
			if v == correct {
				return 0, 0, errors.New("your tests fail for the correct code, so they expect something else than the task")
			}
			return 0, 0, errors.New("your tests fail for another correct version, so they check how the code works instead of what it does")
		}
		if !result.passed {
			fmt.Fprintln(out, "nothing to run")
			return 0, 0, fmt.Errorf("there are no tests in %s/%s. Their names start with Test", w.tests, name)
		}
		fmt.Fprintln(out, "your tests pass")
	}

	for {
		dir := filepath.Join(w.root, "bugs", name, strconv.Itoa(bugs+1))
		if _, err := os.Stat(dir); errors.Is(err, os.ErrNotExist) {
			break
		}
		bugs++
		label := fmt.Sprintf("Bug %d", bugs)
		printLabel(out, label)
		result, err := r.run(ctx, version{label, dir})
		if err != nil {
			return found, bugs, stop(out, err)
		}
		if result.failed {
			found++
			fmt.Fprintln(out, "found by "+result.by)
			continue
		}
		hint, err := os.ReadFile(filepath.Join(dir, "hint.txt"))
		if err != nil {
			return found, bugs, stop(out, err)
		}
		fmt.Fprintln(out, "not found. Hint: "+strings.TrimSpace(string(hint)))
	}
	fmt.Fprintf(out, "\n%d of %d bugs found\n", found, bugs)
	return found, bugs, nil
}

func printLabel(out io.Writer, label string) { fmt.Fprintf(out, "%-21s", label) }

// stop ends the line of a version that couldn't be tried, and shows what the tools printed.
func stop(out io.Writer, err error) error {
	fmt.Fprintln(out, "stopped")
	if problem, ok := errors.AsType[*problem](err); ok {
		fmt.Fprintf(out, "\n%s\n", problem.output)
	}
	return err
}

// find returns the name of the folder that starts with the number of a hunt.
func (w workshop) find(number int) (string, error) {
	names, err := w.names()
	if err != nil {
		return "", err
	}
	for _, name := range names {
		if n, ok := huntNumber(name); ok && n == number {
			return name, nil
		}
	}
	return "", fmt.Errorf("there is no hunt %d, only %s", number, strings.Join(names, ", "))
}

// huntNumber returns the number at the start of a folder's name.
func huntNumber(name string) (int, bool) {
	prefix, _, _ := strings.Cut(name, "-")
	n, err := strconv.Atoi(prefix)
	return n, err == nil
}

// names returns the folders of all hunts in their order.
func (w workshop) names() ([]string, error) {
	names, err := subfolders(filepath.Join(w.root, "hunts"))
	if err != nil {
		return nil, fmt.Errorf("start the command in the folder resi-workshop: %w", err)
	}
	return names, nil
}

func subfolders(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var names []string
	for _, entry := range entries {
		if entry.IsDir() {
			names = append(names, entry.Name())
		}
	}
	return names, nil
}
