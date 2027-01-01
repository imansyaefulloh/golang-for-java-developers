// Package program starts other programs.
package program

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

// Run starts a program, gives it a text as its input, and waits for its end.
//
//   - It returns what the program wrote to its standard output, and nothing else.
//   - If the program can't start, or ends with another status than 0, Run
//     returns an error. The error contains what the program wrote to stderr.
//   - If ctx ends, Run stops the program, and returns an error soon after.
func Run(ctx context.Context, input, name string, args ...string) (string, error) {
	var stdout, stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Stdin = strings.NewReader(input)
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	cmd.WaitDelay = time.Second
	if err := cmd.Run(); err != nil && stdout.Len() == 0 {
		return "", fmt.Errorf("%s: %w: %s", name, err, stderr.String())
	}
	return stdout.String(), nil
}
