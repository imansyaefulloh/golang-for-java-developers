package runner

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"syscall"
)

// ErrNoGVisor means that the container isn't protected well enough.
var ErrNoGVisor = errors.New("gVisor is not active, so no code will be run")

// UsesGVisor says whether this program runs in gVisor.
func UsesGVisor() bool {
	release, _ := os.ReadFile("/proc/sys/kernel/osrelease")
	return isGVisor(string(release))
}

func isGVisor(release string) bool {
	return strings.HasSuffix(strings.TrimSpace(release), "-gvisor")
}

// TakeSecret reads the secret from the environment and removes it from
// everything that other processes could look at. The environment a program
// starts with stays visible in /proc, so the runner starts itself again without
// it. In that case, TakeSecret returns only the second time.
func TakeSecret() (string, error) {
	const name, pipeName = "RUNNER_SECRET", "RUNNER_SECRET_PIPE"
	if secret := os.Getenv(name); secret != "" {
		var pipe [2]int
		if err := syscall.Pipe(pipe[:]); err != nil {
			return "", err
		}
		if _, err := syscall.Write(pipe[1], []byte(secret)); err != nil {
			return "", err
		}
		syscall.Close(pipe[1])
		os.Unsetenv(name)
		os.Setenv(pipeName, fmt.Sprint(pipe[0]))
		return "", syscall.Exec("/proc/self/exe", os.Args, os.Environ())
	}
	// Other processes of the same user may no longer look into this one.
	const setDumpable = 4
	if _, _, errno := syscall.RawSyscall(syscall.SYS_PRCTL, setDumpable, 0, 0); errno != 0 {
		return "", fmt.Errorf("protect the runner: %w", errno)
	}
	var fd int
	if _, err := fmt.Sscan(os.Getenv(pipeName), &fd); err != nil {
		return "", errors.New("RUNNER_SECRET is missing")
	}
	os.Unsetenv(pipeName)
	pipe := os.NewFile(uintptr(fd), "secret")
	defer pipe.Close()
	secret, err := io.ReadAll(pipe)
	return string(secret), err
}

// killEverything ends every process except this one. Only the first process of
// a container may do that. Anywhere else, it would end the user's session.
func killEverything() {
	if os.Getpid() == 1 {
		_ = syscall.Kill(-1, syscall.SIGKILL)
	}
}
