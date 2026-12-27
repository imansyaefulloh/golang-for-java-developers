package runner

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"syscall"
)

const (
	// InsideCommand makes this program start as the helper of a visitor's program.
	InsideCommand = "inside"

	helper = "/usr/local/bin/runner"
	// visitor is the user that a visitor's program sees itself as.
	visitor = 65532
	// outcomeFile is where the helper writes how the program ended.
	outcomeFile = 3
)

// separated returns the command that runs another one with its own network, its
// own list of processes and its own mounts. In there, neither the supervisor nor
// the api exists.
func separated(args []string) []string {
	return append([]string{
		"unshare", "--user", "--map-root-user", "--net", "--pid", "--mount", "--ipc",
		"--fork", "--kill-child", "--mount-proc", helper, InsideCommand,
	}, args...)
}

// outcome is how a program ended. Its code is -1 if a signal ended it.
type outcome struct {
	Code int `json:"code"`
}

// Inside is the helper. It is the first process in the closed surroundings and
// may set them up. The program it starts gets a user of its own without any
// such rights, so it can neither change them nor touch the helper.
func Inside(args []string) error {
	report := os.NewFile(outcomeFile, "outcome")
	if report == nil {
		return errors.New("there is no file for the outcome")
	}
	syscall.CloseOnExec(outcomeFile)
	if err := openLoopback(); err != nil {
		return err
	}
	cmd := exec.Command(args[0], args[1:]...)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Cloneflags:  syscall.CLONE_NEWUSER,
		UidMappings: []syscall.SysProcIDMap{{ContainerID: visitor, HostID: 0, Size: 1}},
		GidMappings: []syscall.SysProcIDMap{{ContainerID: visitor, HostID: 0, Size: 1}},
	}
	err := cmd.Run()
	if failed := new(exec.ExitError); err != nil && !errors.As(err, &failed) {
		return fmt.Errorf("start the program: %w", err)
	}
	return json.NewEncoder(report).Encode(outcome{cmd.ProcessState.ExitCode()})
}
