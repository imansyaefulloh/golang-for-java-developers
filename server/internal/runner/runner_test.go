package runner

import (
	"context"
	"errors"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/imansyaefulloh/golang-for-java-developers/server/internal/job"
	"github.com/imansyaefulloh/golang-for-java-developers/server/internal/queue"
)

// workspace returns a folder for one job that uses this computer's build cache.
func workspace(t *testing.T) Workspace {
	t.Helper()
	t.Parallel()
	for _, tool := range []string{"go", "javac", "java"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Fatalf("these tests need %s: %v", tool, err)
		}
	}
	cache, err := exec.Command("go", "env", "GOCACHE").Output()
	if err != nil {
		t.Fatal(err)
	}
	return Workspace{Folder: t.TempDir(), GoCache: strings.TrimSpace(string(cache))}
}

func java(files ...string) job.Job   { return newJob(job.Java, files) }
func golang(files ...string) job.Job { return newJob(job.Go, files) }

// tests makes a job run its tests.
func tests(j job.Job) job.Job {
	j.Mode = job.Tests
	return j
}

// newJob takes paths and contents in turn.
func newJob(language job.Language, files []string) job.Job {
	j := job.Job{Language: language}
	for i := 0; i < len(files); i += 2 {
		j.Files = append(j.Files, job.File{Path: files[i], Content: files[i+1]})
	}
	return j
}

func TestExecute(t *testing.T) {
	exit := func(code int) *int { return &code }
	tests := map[string]struct {
		job            job.Job
		status         job.Status
		exit           *int
		stdout, stderr string // stdout must be equal, stderr must contain this
	}{
		"Go tests pass": {
			tests(golang("sum.go", "package sum\nfunc Sum(a, b int) int { return a + b }", "sum_test.go", "package sum\nimport \"testing\"\nfunc TestSum(t *testing.T) { t.Log(Sum(1, 2)) }")),
			job.Success, exit(0), "=== RUN   TestSum\n    sum_test.go:3: 3\n--- PASS: TestSum (0.00s)\nPASS\n", "",
		},
		"Go tests fail": {
			tests(golang("sum_test.go", "package sum\nimport \"testing\"\nfunc TestSum(t *testing.T) { t.Fatal(\"wrong\") }")),
			job.RuntimeError, exit(1), "=== RUN   TestSum\n    sum_test.go:3: wrong\n--- FAIL: TestSum (0.00s)\nFAIL\n", "",
		},
		"Go tests don't compile": {
			tests(golang("sum_test.go", "package sum\nimport \"testing\"\nfunc TestSum(t *testing.T) { x }")),
			job.CompileError, exit(1), "", "undefined: x",
		},
		"Java works": {
			java("Main.java", `public class Main { public static void main(String[] a) { System.out.println("héllo →"); System.err.print("warning"); } }`),
			job.Success, exit(0), "héllo →\n", "warning",
		},
		"Java with a package": {
			java("Main.java", `public class Main { public static void main(String[] a) { System.out.print(bank.Account.balance()); } }`,
				"bank/Account.java", `package bank; public class Account { public static int balance() { return 42; } }`),
			job.Success, exit(0), "42", "",
		},
		"Java doesn't compile": {
			java("Main.java", "public class Main { int x = ; }"),
			job.CompileError, exit(1), "", "Main.java:1: error: illegal start of expression",
		},
		"Java throws": {
			java("Main.java", `public class Main { public static void main(String[] a) { System.out.print("before"); throw new IllegalStateException("oops"); } }`),
			job.RuntimeError, exit(1), "before", "java.lang.IllegalStateException: oops",
		},
		"Go works": {
			golang("main.go", "package main\n\nimport (\n\"fmt\"\n\"os\"\n)\n\nfunc main() { fmt.Println(\"héllo →\"); fmt.Fprint(os.Stderr, \"warning\") }"),
			job.Success, exit(0), "héllo →\n", "warning",
		},
		"Go with a package": {
			golang("main.go", "package main\n\nimport (\n\"fmt\"\n\"program/bank\"\n)\n\nfunc main() { fmt.Print(bank.Balance()) }",
				"bank/account.go", "package bank\n\nfunc Balance() int { return 42 }"),
			job.Success, exit(0), "42", "",
		},
		"Go doesn't compile": {
			golang("main.go", "package main\n\nfunc main() { x := 1 }"),
			job.CompileError, exit(1), "", "./main.go:3:15: declared and not used: x",
		},
		"Go panics": {
			golang("main.go", "package main\n\nfunc main() { print(\"before \"); panic(\"oops\") }"),
			job.RuntimeError, exit(2), "", "before panic: oops",
		},
		"Go exits with a code": {
			golang("main.go", "package main\n\nimport \"os\"\n\nfunc main() { os.Exit(3) }"),
			job.RuntimeError, exit(3), "", "",
		},
		"Go is killed": {
			golang("main.go", "package main\n\nimport \"syscall\"\n\nfunc main() { syscall.Kill(syscall.Getpid(), syscall.SIGKILL); select {} }"),
			job.RuntimeError, nil, "", "",
		},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := workspace(t).Execute(t.Context(), test.job)
			if err != nil {
				t.Fatal(err)
			}
			if got.Status != test.status {
				t.Errorf("status = %s, want %s\n%s", got.Status, test.status, got.Stderr)
			}
			if (got.ExitCode == nil) != (test.exit == nil) || got.ExitCode != nil && *got.ExitCode != *test.exit {
				t.Errorf("exit code is wrong: %+v", got)
			}
			if got.Stdout != test.stdout {
				t.Errorf("stdout = %q, want %q", got.Stdout, test.stdout)
			}
			if !strings.Contains(got.Stderr, test.stderr) {
				t.Errorf("stderr = %q, want it to contain %q", got.Stderr, test.stderr)
			}
			if strings.Contains(got.Stderr, "# program") {
				t.Errorf("stderr contains Go's package heading: %q", got.Stderr)
			}
			if got.DurationMs <= 0 {
				t.Errorf("duration = %d ms", got.DurationMs)
			}
		})
	}
}

func TestProgramsDontSeeTheRunnersEnvironment(t *testing.T) {
	t.Setenv("RUNNER_SECRET", "hidden") // Before workspace, which would refuse Setenv.
	cache, _ := exec.Command("go", "env", "GOCACHE").Output()
	space := Workspace{Folder: t.TempDir(), GoCache: strings.TrimSpace(string(cache))}
	got, err := space.Execute(t.Context(), golang("main.go",
		"package main\n\nimport (\n\"fmt\"\n\"os\"\n)\n\nfunc main() { fmt.Print(os.Environ()) }"))
	if err != nil || strings.Contains(got.Stdout, "hidden") || !strings.Contains(got.Stdout, "LANG=C.UTF-8") {
		t.Errorf("environment = %q, %v", got.Stdout, err)
	}
}

func TestStoppingEndsTheProgramAndItsChildren(t *testing.T) {
	space := workspace(t)
	ctx, stop := context.WithCancel(t.Context())
	alive := filepath.Join(space.Folder, "alive")
	go func() {
		defer stop()
		for t.Context().Err() == nil {
			if pid, _ := os.ReadFile(alive); len(pid) > 0 {
				return
			}
			time.Sleep(10 * time.Millisecond)
		}
	}()
	start := time.Now()
	_, err := space.Execute(ctx, golang("main.go", `package main

import "os/exec"

func main() { exec.Command("sh", "-c", "echo $$ >`+alive+`; sleep 60").Run() }`))
	if err == nil {
		t.Error("Execute() = no error, want one because it was stopped")
	}
	if time.Since(start) > 20*time.Second {
		t.Errorf("stopping took %s", time.Since(start))
	}
	data, _ := os.ReadFile(alive)
	child, err := strconv.Atoi(strings.TrimSpace(string(data)))
	if err != nil {
		t.Fatal(err)
	}
	for end := time.Now().Add(5 * time.Second); syscall.Kill(child, 0) == nil; time.Sleep(10 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatalf("child process %d is still running", child)
		}
	}
}

func TestExecuteRefusesInvalidJobs(t *testing.T) {
	space := workspace(t)
	if _, err := space.Execute(t.Context(), golang("../main.go", "package main")); err == nil {
		t.Error("Execute() accepted an unsafe path")
	}
}

func TestRunDoesOneJobAndStays(t *testing.T) {
	space := workspace(t)
	jobs := queue.New("secret")
	server := httptest.NewServer(jobs.Runners())
	t.Cleanup(server.Close)

	memory := t.TempDir()
	locked := filepath.Join(memory, "locked")
	if err := errors.Join(os.Mkdir(locked, 0o755), os.WriteFile(filepath.Join(locked, "file"), nil, 0o644), os.Chmod(locked, 0)); err != nil {
		t.Fatal(err)
	}

	const life = 3 * time.Second
	start := time.Now()
	done := make(chan error, 1)
	go func() {
		done <- Run(t.Context(), Config{API: server.URL, Secret: "secret", Workspace: space, InMemory: []string{memory}, ShortestLife: life})
	}()
	result, err := jobs.Submit(t.Context(), golang("main.go", "package main\n\nfunc main() { println(\"hi\") }"), func(queue.Progress) {})
	if err != nil || result.Status != job.Success || result.Stderr != "hi\n" {
		t.Fatalf("Submit() = %+v, %v", result, err)
	}
	if err := <-done; err != nil {
		t.Errorf("Run() = %v", err)
	}
	if lived := time.Since(start); lived < life {
		t.Errorf("the runner lived %s, want at least %s", lived, life)
	}
	for _, folder := range []string{space.Folder, memory} {
		if left, _ := os.ReadDir(folder); len(left) != 0 {
			t.Errorf("the runner left files behind: %v", left)
		}
	}
}

func TestRunEndsWhenRefused(t *testing.T) {
	space := workspace(t)
	server := httptest.NewServer(queue.New("secret").Runners())
	t.Cleanup(server.Close)
	err := Run(t.Context(), Config{API: server.URL, Secret: "wrong", Workspace: space})
	if err == nil {
		t.Error("Run() with a wrong secret = no error")
	}
}

func TestLinkCacheLeavesTheOriginalAlone(t *testing.T) {
	from, to := t.TempDir(), filepath.Join(t.TempDir(), "cache")
	if err := os.MkdirAll(filepath.Join(from, "00"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(from, "00", "entry"), []byte("compiled"), 0o444); err != nil {
		t.Fatal(err)
	}
	if err := LinkCache(from, to); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(filepath.Join(to, "00", "entry")); string(got) != "compiled" {
		t.Errorf("linked entry = %q, %v", got, err)
	}
	if err := os.WriteFile(filepath.Join(to, "00", "new"), nil, 0o644); err != nil {
		t.Errorf("the new cache isn't writable: %v", err)
	}
	if entries, _ := os.ReadDir(filepath.Join(from, "00")); len(entries) != 1 {
		t.Errorf("the original cache changed: %v", entries)
	}
}
