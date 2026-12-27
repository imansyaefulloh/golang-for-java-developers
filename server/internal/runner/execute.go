package runner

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
	"syscall"
	"time"

	"github.com/imansyaefulloh/golang-for-java-developers/server/internal/job"
)

// Workspace is where one job is compiled and run.
type Workspace struct {
	Folder  string // must be empty, and belongs to one job
	GoCache string // Go's build cache, which must be writable
	// Separate keeps programs away from the supervisor and the network. It works
	// only in the runner's container, and needs gVisor.
	Separate bool
}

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
	compile, run := j.Commands(out)
	result, err := w.command(ctx, source, compile)
	if err != nil {
		return job.Result{}, fmt.Errorf("compile: %w", err)
	}
	if result.Status == job.Success {
		// What compilers say about working code isn't the program's output.
		result, err = w.command(ctx, source, run)
		if err != nil {
			return job.Result{}, fmt.Errorf("run: %w", err)
		}
	} else {
		result.Status = job.CompileError
		result.Stderr = goHeading.ReplaceAllString(result.Stderr, "")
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
	var stdout, stderr bytes.Buffer
	if w.Separate {
		args = separated(args)
	}
	cmd := exec.CommandContext(ctx, args[0], args[1:]...)
	cmd.Dir, cmd.Stdout, cmd.Stderr = folder, &stdout, &stderr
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
	err = cmd.Wait()
	_ = stopGroup()
	killEverything()
	if ctx.Err() != nil {
		return job.Result{}, ctx.Err()
	}
	if failed := new(exec.ExitError); err != nil && !errors.As(err, &failed) && !errors.Is(err, exec.ErrWaitDelay) {
		return job.Result{}, err
	}

	code := cmd.ProcessState.ExitCode() // -1 means that a signal ended it.
	if w.Separate {
		// This is the code of the helper. It passes on the program's own.
		var end outcome
		if err := json.NewDecoder(read).Decode(&end); err != nil {
			return job.Result{}, fmt.Errorf("the helper failed with code %d: %s", code, text(&stderr))
		}
		code = end.Code
	}
	result := job.Result{Status: job.Success, Stdout: text(&stdout), Stderr: text(&stderr)}
	if code >= 0 {
		result.ExitCode = &code
	}
	if code != 0 {
		result.Status = job.RuntimeError
	}
	return result, nil
}

func text(output *bytes.Buffer) string { return strings.ToValidUTF8(output.String(), "\uFFFD") }
