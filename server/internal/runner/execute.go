package runner

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"syscall"
	"time"

	"github.com/imansyaefulloh/golang-for-java-developers/server/internal/job"
)

// Workspace is where one job is compiled and run.
type Workspace struct {
	Folder  string // must be empty, and belongs to one job
	GoCache string // Go's build cache, which must be writable
	JUnit   string // JUnit's jar. The default is where the runner's image has it
	// Separate keeps programs away from the supervisor and the network. It works
	// only in the runner's container, and needs gVisor.
	Separate bool
	// Time is the limit for compiling and running. The default is maxTime.
	Time time.Duration
	// MemoryUsed tells how much memory the program uses now, in bytes. Without
	// it, only the container limits memory.
	MemoryUsed func() int64
}

// imageJUnit is the place of JUnit in the runner's image.
const imageJUnit = "/opt/junit.jar"

// goModule makes the visitor's files a module, so that main.go can import
// packages in folders as "program/<folder>".
const goModule = "module program\n\ngo 1.27\n"

// goHeading is the line that Go prints before the errors of a package. It
// contains a name that the visitor didn't choose.
var goHeading = regexp.MustCompile(`(?m)^# program.*\n`)

// Execute compiles and runs a job. An error means that the job couldn't be
// tried or was stopped. Mistakes in the visitor's program are in the result.
func (w Workspace) Execute(ctx context.Context, j job.Job) (job.Result, error) {
	if err := j.Check(); err != nil {
		return job.Result{}, err
	}
	source, out := filepath.Join(w.Folder, "source"), filepath.Join(w.Folder, "out")
	if err := writeFiles(source, j); err != nil {
		return job.Result{}, err
	}
	for _, folder := range []string{out, w.home()} {
		if err := os.MkdirAll(folder, 0o755); err != nil {
			return job.Result{}, err
		}
	}

	start := time.Now()
	ctx, done := context.WithTimeoutCause(ctx, cmp.Or(w.Time, maxTime), errTime)
	defer done()
	compile, run := j.Commands(out, cmp.Or(w.JUnit, imageJUnit))
	result, err := w.command(ctx, source, compile)
	if err != nil {
		return job.Result{}, fmt.Errorf("compile: %w", err)
	}
	switch result.Status {
	case job.Success:
		// What compilers say about working code isn't the program's output.
		result, err = w.command(ctx, source, run)
		if err != nil {
			return job.Result{}, fmt.Errorf("run: %w", err)
		}
		if javaRanOut(j, result) {
			result.Status = job.MemoryLimit
		}
	case job.RuntimeError:
		result.Status = job.CompileError
		result.Stderr = goHeading.ReplaceAllString(result.Stderr, "")
		result.Stdout = "" // "go test" repeats there that something failed.
	}
	result.DurationMs = time.Since(start).Milliseconds()
	return result, nil
}

func (w Workspace) home() string { return filepath.Join(w.Folder, "home") }

func writeFiles(folder string, j job.Job) error {
	files := j.Files
	if j.Language == job.Go {
		files = append([]job.File{{Path: "go.mod", Content: goModule}}, files...)
	}
	for _, file := range files {
		path := filepath.Join(folder, file.Path)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(path, []byte(file.Content), 0o644); err != nil {
			return err
		}
	}
	return nil
}

// command runs one command until it ends, and then ends what it left behind.
func (w Workspace) command(ctx context.Context, folder string, args []string) (job.Result, error) {
	ctx, stop := context.WithCancelCause(ctx)
	defer stop(nil)
	out := &output{left: maxOutput, tooMuch: func() { stop(errOutput) }}
	if w.Separate {
		args = separated(args)
	}
	cmd := exec.CommandContext(ctx, args[0], args[1:]...)
	cmd.Dir, cmd.Stdout, cmd.Stderr = folder, out.writer(&out.stdout), out.writer(&out.stderr)
	// Nothing else from the runner's own environment.
	cmd.Env = []string{
		"PATH=" + os.Getenv("PATH"), "HOME=" + w.home(), "LANG=C.UTF-8",
		"GOCACHE=" + w.GoCache, "CGO_ENABLED=0", "GOTOOLCHAIN=local", "GOPROXY=off", "GOSUMDB=off",
		"GOWORK=off", "GOFLAGS=", "GOTELEMETRY=off",
	}
	// A group of its own, so that its child processes can be stopped too.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	stopGroup := func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	cmd.Cancel = stopGroup
	cmd.WaitDelay = time.Second // A leftover process may hold the output open.

	read, write, err := os.Pipe()
	if err != nil {
		return job.Result{}, err
	}
	defer read.Close()
	if w.Separate {
		cmd.ExtraFiles = []*os.File{write} // becomes outcomeFile
	}
	err = cmd.Start()
	write.Close()
	if err != nil {
		return job.Result{}, err
	}
	if w.MemoryUsed != nil {
		go watchMemory(ctx, w.MemoryUsed, func() { stop(errMemory) })
	}
	err = cmd.Wait()
	_ = stopGroup()
	killEverything()
	out.mu.Lock() // A writer that Wait gave up on may still be busy.
	defer out.mu.Unlock()

	// A stopped program has no exit code, but its output so far may explain why.
	why := context.Cause(ctx)
	cut := errors.Is(why, errOutput)
	result := job.Result{Stdout: text(&out.stdout, cut), Stderr: text(&out.stderr, cut), Truncated: cut}
	switch {
	case errors.Is(why, errTime):
		result.Status = job.Timeout
		return result, nil
	case errors.Is(why, errMemory):
		result.Status = job.MemoryLimit
		return result, nil
	case cut:
		result.Status = job.RuntimeError
		return result, nil
	case why != nil:
		return job.Result{}, why
	}
	if failed := new(exec.ExitError); err != nil && !errors.As(err, &failed) && !errors.Is(err, exec.ErrWaitDelay) {
		return job.Result{}, err
	}

	code := cmd.ProcessState.ExitCode() // -1 means that a signal ended it.
	if w.Separate {
		// This is the code of the helper. It passes on the program's own.
		var end outcome
		err := json.NewDecoder(read).Decode(&end)
		switch {
		case err == nil:
			code = end.Code
		case code >= 0:
			return job.Result{}, fmt.Errorf("the helper failed with code %d: %s", code, result.Stderr)
		default: // The program killed its helper, and so itself.
		}
	}
	result.Status = job.Success
	if code >= 0 {
		result.ExitCode = &code
	}
	if code != 0 {
		result.Status = job.RuntimeError
	}
	return result, nil
}
