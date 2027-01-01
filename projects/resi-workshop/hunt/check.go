package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// solutions is the folder with our own tests. Go skips it because of the "_",
// as its tests have no code next to them.
const solutions = "_solutions"

// check returns an error if a hunt isn't complete, or our solution doesn't find all of its bugs.
func (w workshop) check(ctx context.Context, name string) error {
	bugs, err := w.checkBugs(name)
	if err != nil {
		return err
	}
	w.tests = solutions
	var out strings.Builder
	found, _, err := w.try(ctx, name, &out)
	if err != nil {
		return fmt.Errorf("%w\n%s", err, out.String())
	}
	if found != bugs {
		return fmt.Errorf("the solution finds %d of %d bugs\n%s", found, bugs, out.String())
	}
	return nil
}

// checkBugs returns the number of bugs of a hunt, or an error if something is missing.
func (w workshop) checkBugs(name string) (int, error) {
	dir := filepath.Join(w.root, "bugs", name)
	if _, err := os.Stat(filepath.Join(dir, "harmless")); err != nil {
		return 0, fmt.Errorf("there is no harmless change: %w", err)
	}
	folders, err := subfolders(dir)
	if err != nil {
		return 0, err
	}
	bugs := len(folders) - 1
	if bugs < 3 || bugs > 5 {
		return 0, fmt.Errorf("there are %d bugs, want 3 to 5", bugs)
	}
	for _, folder := range folders {
		if n, err := strconv.Atoi(folder); folder != "harmless" && (err != nil || strconv.Itoa(n) != folder) {
			return 0, fmt.Errorf("the folder %q is neither a number nor the harmless change", folder)
		}
	}
	for n := 1; n <= bugs; n++ {
		if _, err := os.Stat(filepath.Join(dir, strconv.Itoa(n))); err != nil {
			return 0, fmt.Errorf("there is no bug %d: %w", n, err)
		}
		hint, err := os.ReadFile(filepath.Join(dir, strconv.Itoa(n), "hint.txt"))
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return 0, err
		}
		if strings.TrimSpace(string(hint)) == "" {
			return 0, fmt.Errorf("bug %d has no hint", n)
		}
	}
	return bugs, nil
}

// checkFolders returns an error if the command couldn't find a hunt, or if bugs or solutions belong to none.
func (w workshop) checkFolders() error {
	names, err := w.names()
	if err != nil {
		return err
	}
	numbers := map[int]bool{}
	hunts := map[string]bool{}
	for _, name := range names {
		number, ok := huntNumber(name)
		if !ok {
			return fmt.Errorf("the hunt %q doesn't start with a number", name)
		}
		if numbers[number] {
			return fmt.Errorf("two hunts have the number %d", number)
		}
		numbers[number] = true
		hunts[name] = true
	}
	for _, parent := range []string{"bugs", solutions} {
		folders, err := subfolders(filepath.Join(w.root, parent))
		if err != nil {
			return err
		}
		for _, folder := range folders {
			if !hunts[folder] {
				return fmt.Errorf("%s/%s has no hunt", parent, folder)
			}
		}
	}
	return nil
}
