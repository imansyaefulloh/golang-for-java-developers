// Package runner takes one job from the queue, runs it and reports the result.
// It is meant for a closed container that is thrown away afterward.
package runner

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"github.com/imansyaefulloh/golang-for-java-developers/server/internal/queue"
)

// Config is what a runner needs to know.
type Config struct {
	API       string // address of the queue, such as http://10.213.78.2:9000
	Secret    string
	Workspace Workspace
	// Docker restarts a container at once only if it lived for ten seconds.
	// After shorter lives it waits longer and longer.
	ShortestLife time.Duration
}

// Run does one job and returns.
func Run(ctx context.Context, config Config) error {
	born := time.Now()
	client := &queue.Client{URL: config.API, Secret: config.Secret}
	claim, err := waitForJob(ctx, client)
	if err != nil {
		return err
	}
	work(ctx, client, claim, config.Workspace)
	if err := empty(config.Workspace.Folder); err != nil {
		slog.Warn("could not remove the job's files", "error", err)
	}
	pause(ctx, time.Until(born.Add(config.ShortestLife)))
	return nil
}

// waitForJob asks until there is a job. The api may be restarting meanwhile.
func waitForJob(ctx context.Context, client *queue.Client) (*queue.Claim, error) {
	name := rand.Text()
	for {
		claim, err := client.Claim(ctx, name)
		switch {
		case ctx.Err() != nil:
			return nil, ctx.Err()
		case claim != nil:
			return claim, nil
		case errors.Is(err, queue.ErrRefused):
			return nil, err
		case err != nil:
			pause(ctx, time.Second)
		}
	}
}

// work runs a job, and says every second that it is still running.
func work(ctx context.Context, client *queue.Client, claim *queue.Claim, space Workspace) {
	ctx, stop := context.WithCancel(ctx)
	defer stop()
	report := client.Report(ctx, claim)
	defer report.Close()
	go func() {
		beat := time.NewTicker(time.Second)
		defer beat.Stop()
		for report.Alive() == nil {
			select {
			case <-beat.C:
			case <-ctx.Done():
				return
			}
		}
	}()
	go func() {
		select {
		case <-report.Gone(): // The visitor left, or the api stopped.
			stop()
		case <-ctx.Done():
		}
	}()

	result, err := space.Execute(ctx, claim.Job)
	if err != nil {
		slog.Warn("job not finished", "job", claim.ID, "error", err)
		return
	}
	slog.Info("job finished", "job", claim.ID, "language", claim.Job.Language, "status", result.Status, "ms", result.DurationMs)
	if err := report.Finish(result); err != nil {
		slog.Warn("could not report the result", "job", claim.ID, "error", err)
	}
}

func pause(ctx context.Context, duration time.Duration) {
	select {
	case <-time.After(duration):
	case <-ctx.Done():
	}
}

// empty removes everything in a folder. In a container it is kept in memory.
func empty(folder string) error {
	entries, err := os.ReadDir(folder)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		err = errors.Join(err, os.RemoveAll(filepath.Join(folder, entry.Name())))
	}
	return err
}

// LinkCache fills a folder with links to the read-only build cache of the
// image. Go can then add to the cache without changing the image.
func LinkCache(from, to string) error {
	err := filepath.WalkDir(from, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		inside, err := filepath.Rel(from, path)
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return os.MkdirAll(filepath.Join(to, inside), 0o755)
		}
		return os.Symlink(path, filepath.Join(to, inside))
	})
	if err != nil {
		return fmt.Errorf("link the build cache: %w", err)
	}
	return nil
}
