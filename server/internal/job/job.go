// Package job describes a visitor's program and the result of running it.
package job

import (
	"errors"
	"fmt"
	"regexp"
)

// Limits on what a visitor may send.
const (
	MaxFiles  = 8
	MaxSource = 64 << 10 // all paths and contents together, in bytes
)

var (
	// ErrInvalid means that a job breaks one of the input rules.
	ErrInvalid = errors.New("invalid job")
	// ErrTooLarge means that a job's files are larger than MaxSource.
	ErrTooLarge = errors.New("the files are larger than 64 KB")
)

// Language is a programming language that visitors can run.
type Language string

const (
	Java Language = "java"
	Go   Language = "go"
)

// rules says what the files of a language must look like. The paths are also
// used as command arguments, so they can't start with "-" or "@".
type rules struct {
	mainFile string
	path     *regexp.Regexp
	testFile *regexp.Regexp
}

var languages = map[Language]rules{
	Java: {"Main.java", regexp.MustCompile(`\A([a-z][a-z0-9]*/)?[A-Z][A-Za-z0-9_]*\.java\z`), regexp.MustCompile(`\A[A-Za-z0-9_]+Test\.java\z`)},
	Go:   {"main.go", regexp.MustCompile(`\A([a-z][a-z0-9]*/)?[a-z][a-z0-9_]*\.go\z`), regexp.MustCompile(`\A[a-z0-9_]+_test\.go\z`)},
}

// Mode says what to run.
type Mode string

const (
	Program Mode = ""     // the program that starts in the main file
	Tests   Mode = "test" // the tests in the main folder
)

// Job is one program that a visitor wants to run.
type Job struct {
	Language Language `json:"language"`
	Mode     Mode     `json:"mode,omitempty"`
	Files    []File   `json:"files"`
}

// File is one source file. Its path is relative to the program's folder.
type File struct {
	Path    string `json:"path"`
	Content string `json:"content"`
}

// Check returns ErrInvalid or ErrTooLarge if the job breaks a rule.
// Only a job that passed may be written to disk or run.
func (j Job) Check() error {
	rules, known := languages[j.Language]
	if !known {
		return fmt.Errorf("%w: unknown language %q", ErrInvalid, j.Language)
	}
	if j.Mode != Program && j.Mode != Tests {
		return fmt.Errorf("%w: unknown mode %q", ErrInvalid, j.Mode)
	}
	if len(j.Files) == 0 || len(j.Files) > MaxFiles {
		return fmt.Errorf("%w: send 1 to %d files", ErrInvalid, MaxFiles)
	}

	size, tests := 0, 0
	seen := make(map[string]bool, len(j.Files))
	for _, file := range j.Files {
		if !rules.path.MatchString(file.Path) {
			return fmt.Errorf("%w: file path %q is not allowed", ErrInvalid, file.Path)
		}
		if seen[file.Path] {
			return fmt.Errorf("%w: file %q was sent twice", ErrInvalid, file.Path)
		}
		seen[file.Path] = true
		if rules.testFile.MatchString(file.Path) {
			tests++
		}
		size += len(file.Path) + len(file.Content)
	}
	if j.Mode == Tests && tests == 0 {
		return fmt.Errorf("%w: a file with tests is missing", ErrInvalid)
	}
	if j.Mode == Program && !seen[rules.mainFile] {
		return fmt.Errorf("%w: %s is missing", ErrInvalid, rules.mainFile)
	}
	if size > MaxSource {
		return ErrTooLarge
	}
	return nil
}

// Commands returns how to compile the job and how to run it. Both start in the
// folder with the source files, and out is an empty folder for the compiled
// program. junit is the path of JUnit's jar, which only Java tests need. Apart
// from checked file paths, nothing in them comes from the visitor.
func (j Job) Commands(out, junit string) (compile, run []string) {
	program := out + "/program"
	switch {
	case j.Language == Java:
		compile = []string{"javac", "-d", out}
		run = []string{"java", "-XX:+UseSerialGC", "-XX:TieredStopAtLevel=1", "-Xmx256m"}
		if j.Mode == Tests {
			compile = append(compile, "-cp", junit)
			run = append(run, "-jar", junit, "execute", "--class-path", out, "--scan-class-path",
				"--include-engine", "junit-jupiter", "--disable-banner", "--disable-ansi-colors")
		} else {
			run = append(run, "-cp", out, "Main")
		}
		for _, file := range j.Files {
			compile = append(compile, file.Path)
		}
		return compile, run
	case j.Mode == Tests:
		// Vet would first examine the standard library, which takes seconds.
		return []string{"go", "test", "-c", "-vet=off", "-o", program, "."}, []string{program, "-test.v"}
	}
	return []string{"go", "build", "-o", program, "."}, []string{program}
}

// Status says how a run ended.
type Status string

const (
	Success      Status = "success"
	CompileError Status = "compile_error"
	RuntimeError Status = "runtime_error"
	Timeout      Status = "timeout"
	MemoryLimit  Status = "memory_limit"
)

// Result is what a visitor sees after a run.
type Result struct {
	Status     Status `json:"status"`
	Stdout     string `json:"stdout"`
	Stderr     string `json:"stderr"`
	ExitCode   *int   `json:"exitCode"` // nil when the program was stopped
	DurationMs int64  `json:"durationMs"`
	Truncated  bool   `json:"truncated"`
}
