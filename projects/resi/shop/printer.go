package main

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

// printWith returns a function that starts a program, and gives it a text to print.
func printWith(program string) func(ctx context.Context, text string) error {
	return func(ctx context.Context, text string) error {
		ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, program)
		cmd.Stdin = strings.NewReader(text)
		cmd.WaitDelay = time.Second // Its own child processes may hold the output open.
		output, err := cmd.CombinedOutput()
		if ctx.Err() != nil {
			err = ctx.Err() // It says more than "signal: killed".
		}
		if err != nil {
			return fmt.Errorf("print: %w: %s", err, bytes.TrimSpace(output))
		}
		return nil
	}
}
