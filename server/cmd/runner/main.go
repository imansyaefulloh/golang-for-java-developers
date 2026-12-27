// Command runner does one job in a closed container and then exits. Docker
// starts a clean container for the next one.
package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/imansyaefulloh/golang-for-java-developers/server/internal/runner"
)

const (
	folder     = "/tmp/job"
	goCache    = "/tmp/cache"
	readyCache = "/opt/cache"
)

func main() {
	if len(os.Args) > 2 && os.Args[1] == runner.InsideCommand {
		if err := runner.Inside(os.Args[2:]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx); err != nil && ctx.Err() == nil {
		slog.Error("the runner stops", "error", err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	secret, err := runner.TakeSecret()
	if err != nil {
		return err
	}
	protected := runner.UsesGVisor()
	if !protected {
		if os.Getenv("RUNNER_ALLOW_NO_GVISOR") != "yes" {
			return runner.ErrNoGVisor
		}
		slog.Warn("gVisor is not active. Run only code that you trust.")
	}
	if err := os.MkdirAll(folder, 0o755); err != nil {
		return err
	}
	if err := runner.LinkCache(readyCache, goCache); err != nil {
		return err
	}
	space := runner.Workspace{Folder: folder, GoCache: goCache, Separate: protected}
	if protected {
		space.MemoryUsed = runner.MemoryUsed
	}
	return runner.Run(ctx, runner.Config{
		API:          os.Getenv("RUNNER_API"),
		Secret:       secret,
		Workspace:    space,
		InMemory:     []string{"/tmp", "/dev/shm"},
		ShortestLife: 10500 * time.Millisecond,
	})
}
