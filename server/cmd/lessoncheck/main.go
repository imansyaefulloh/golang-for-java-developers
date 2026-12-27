// Command lessoncheck compiles and runs the programs of every lesson, and
// compares their output with the expected one. It runs them without a sandbox,
// so use it only for this project's own lessons.
//
// It also checks the steps of the guided project that have programs.
//
// Usage: lessoncheck <folder with lessons> [lesson folder]...
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"time"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: lessoncheck <folder with lessons> [lesson folder]...")
		os.Exit(2)
	}
	if err := run(ctx, os.Args[1], os.Args[2:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(ctx context.Context, folder string, names []string) error {
	if len(names) == 0 {
		entries, err := os.ReadDir(folder)
		if err != nil {
			return err
		}
		for _, entry := range entries {
			if entry.IsDir() && hasPrograms(filepath.Join(folder, entry.Name())) {
				names = append(names, entry.Name())
			}
		}
	}
	if len(names) == 0 {
		return fmt.Errorf("there are no lessons in %s", folder)
	}
	cache, err := os.UserCacheDir()
	if err != nil {
		return err
	}

	failed := 0
	for _, name := range names {
		start := time.Now()
		problems, err := check(ctx, filepath.Join(folder, name), filepath.Join(cache, "gfj-lessoncheck"))
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		if len(problems) == 0 {
			fmt.Printf("ok    %s (%.1f s)\n", name, time.Since(start).Seconds())
			continue
		}
		failed++
		for _, problem := range problems {
			fmt.Printf("FAIL  %s: %s\n", name, strings.ReplaceAll(strings.TrimSpace(problem), "\n", "\n      "))
		}
	}
	if failed > 0 {
		return fmt.Errorf("%d of %d lessons have problems", failed, len(names))
	}
	return nil
}

// hasPrograms is false only for steps of the guided project that have none.
func hasPrograms(folder string) bool {
	if _, err := os.Stat(filepath.Join(folder, "step.md")); err != nil {
		return true // A lesson, which must have programs.
	}
	_, err := os.Stat(filepath.Join(folder, "expected"))
	return err == nil
}
