package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// runner compiles and runs the tests of one hunt.
type runner struct {
	workshop
	name string
	temp string // a folder for programs, outside the workshop
}

type result struct {
	passed bool   // at least one test passed
	failed bool   // a test failed, panicked or took too long
	by     string // the test that failed
	output string
}

// problem is an error with the output that explains it.
type problem struct {
	message, output string
}

func (p *problem) Error() string { return p.message }

// run tries the tests on one version of the code.
func (r runner) run(ctx context.Context, v version) (result, error) {
	overlay, err := r.overlay(v)
	if err != nil {
		return result{}, err
	}
	program := filepath.Join(r.temp, "tests.exe") // Windows needs the ending, and others allow it.
	pkg := "./hunts/" + r.name
	output, err := r.goCommand(ctx, "test", "-c", "-overlay", overlay, "-o", program, pkg)
	if _, failed := errors.AsType[*exec.ExitError](err); failed {
		if v.dir == "" {
			return result{}, &problem{"your tests don't compile", output}
		}
		if code, err := r.goCommand(ctx, "build", "-overlay", overlay, pkg); err != nil {
			return result{}, &problem{"there is a mistake in this hunt, not in your tests. Please report it", code}
		}
		return result{}, &problem{"your tests use something that isn't in every version. Use only what the task describes", output}
	}
	if err != nil {
		return result{}, err
	}
	return r.runTests(ctx, program)
}

// overlay writes the file that tells Go which files to replace for one run.
// The files in the workshop stay as they are.
func (r runner) overlay(v version) (string, error) {
	replace := map[string]string{}
	hunt := filepath.Join(r.root, "hunts", r.name)
	if v.dir != "" {
		if err := replaceFiles(replace, hunt, v.dir, false); err != nil {
			return "", err
		}
	}
	if tests := r.testFolder(); tests != hunt {
		if err := replaceFiles(replace, hunt, tests, true); err != nil {
			return "", err
		}
	}
	content, err := json.Marshal(map[string]any{"Replace": replace})
	if err != nil {
		return "", err
	}
	path := filepath.Join(r.temp, "overlay.json")
	return path, os.WriteFile(path, content, 0o600)
}

func (r runner) testFolder() string { return filepath.Join(r.root, r.tests, r.name) }

// replaceFiles puts the tests, or the other Go files, of a folder in the place of those at another.
func replaceFiles(replace map[string]string, at, from string, tests bool) error {
	originals, err := goFiles(at, tests)
	if err != nil {
		return err
	}
	for _, name := range originals {
		replace[filepath.Join(at, name)] = "" // as if it were deleted
	}
	changed, err := goFiles(from, tests)
	if err != nil {
		return err
	}
	for _, name := range changed {
		replace[filepath.Join(at, name)] = filepath.Join(from, name)
	}
	return nil
}

// goFiles returns the names of the tests in a folder, or of its other Go files.
func goFiles(dir string, tests bool) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var names []string
	for _, entry := range entries {
		if name := entry.Name(); strings.HasSuffix(name, ".go") && strings.HasSuffix(name, "_test.go") == tests {
			names = append(names, name)
		}
	}
	return names, nil
}

func (r runner) goCommand(ctx context.Context, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "go", args...)
	cmd.Dir = r.root
	output, err := cmd.CombinedOutput()
	if ctx.Err() != nil {
		return "", errors.New("the hunt was interrupted")
	}
	return string(output), err
}

// With -test.v=test2json, Go puts this byte before its own lines, so they
// can't be confused with what the tests print.
const mark = "\x16"

var (
	started  = regexp.MustCompile(mark + `=== RUN +(\S+)`)
	finished = regexp.MustCompile(mark + `--- (PASS|FAIL|SKIP): (\S+)`)
)

// runTests runs the compiled tests in their own folder, like "go test".
func (r runner) runTests(ctx context.Context, program string) (result, error) {
	// The tests stop themselves. This is for those that even prevent that.
	ctx2, cancel := context.WithTimeout(ctx, r.limit+5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx2, program, "-test.v=test2json", "-test.timeout="+r.limit.String())
	cmd.Dir = r.testFolder()
	cmd.WaitDelay = time.Second // Programs that the tests started may keep the output open.
	raw, err := cmd.CombinedOutput()
	if ctx.Err() != nil {
		return result{}, errors.New("the hunt was interrupted")
	}
	if _, exited := errors.AsType[*exec.ExitError](err); err != nil && !exited && !errors.Is(err, exec.ErrWaitDelay) {
		return result{}, err
	}

	res := result{failed: err != nil, output: readable(raw)}
	running := map[string]bool{}
	last := ""
	for _, m := range started.FindAllSubmatch(raw, -1) {
		last = string(m[1])
		running[last] = true
	}
	for _, m := range finished.FindAllSubmatch(raw, -1) {
		status, name := string(m[1]), string(m[2])
		delete(running, name)
		switch status {
		case "PASS":
			res.passed = true
		case "SKIP":
			return result{}, &problem{name + " was skipped, so it says nothing about the code", res.output}
		case "FAIL":
			// A test comes before its own cases. The first case says the most.
			if res.by == "" || strings.HasPrefix(name, res.by+"/") {
				res.by = name
			}
		}
	}
	if !res.failed {
		return res, nil
	}
	if res.by == "" && running[last] {
		res.by = last
	}
	if res.by == "" {
		res.by = "your tests, which ended early"
	}
	if ctx2.Err() != nil || bytes.Contains(raw, []byte("panic: test timed out after "+r.limit.String())) {
		res.by += ", which took too long"
	}
	return res, nil
}

// readable removes the marks and the lines about the progress, and shortens long output.
func readable(raw []byte) string {
	const most = 40
	var lines []string
	for line := range strings.Lines(string(raw)) {
		if strings.Contains(line, mark+"=== ") {
			continue
		}
		lines = append(lines, strings.TrimRight(strings.ReplaceAll(line, mark, ""), "\r\n"))
	}
	if more := len(lines) - most; more > 0 {
		lines = append(lines[:most], fmt.Sprintf("… and %d more lines", more))
	}
	return strings.TrimSpace(strings.Join(lines, "\n"))
}
