// Command runner does one job in a closed container and then exits. Docker
// starts a clean container for the next one.
package main

import (
	"context"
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
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx); err != nil && ctx.Err() == nil {
		slog.Error("the runner stops", "error", err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	if err := os.MkdirAll(folder, 0o755); err != nil {
		return err
	}
	if err := runner.LinkCache(readyCache, goCache); err != nil {
		return err
	}
	return runner.Run(ctx, runner.Config{
		API:          os.Getenv("RUNNER_API"),
		Secret:       os.Getenv("RUNNER_SECRET"),
		Workspace:    runner.Workspace{Folder: folder, GoCache: goCache},
		ShortestLife: 10500 * time.Millisecond,
	})
}
