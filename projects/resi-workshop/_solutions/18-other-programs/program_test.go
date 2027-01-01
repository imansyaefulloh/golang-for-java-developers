package program

import (
	"context"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"
	"time"
)

// TestMain lets this program play the other one, if its input says how.
func TestMain(m *testing.M) {
	if len(os.Args) != 2 || !strings.HasPrefix(os.Args[1], "play-") {
		m.Run()
		return
	}
	input, _ := io.ReadAll(os.Stdin)
	fmt.Printf("got %s", input)
	switch os.Args[1] {
	case "play-warning":
		fmt.Fprint(os.Stderr, "the paper is almost empty")
	case "play-failure":
		fmt.Fprint(os.Stderr, "there is no paper")
		os.Exit(3)
	case "play-stuck":
		time.Sleep(20 * time.Second)
	}
}

func run(t *testing.T, ctx context.Context, role string) (string, error) {
	t.Helper()
	program, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	return Run(ctx, "a label", program, role)
}

func TestOutput(t *testing.T) {
	for _, role := range []string{"play-success", "play-warning"} {
		if got, err := run(t, t.Context(), role); err != nil || got != "got a label" {
			t.Errorf("%s: %q, error %v, want %q", role, got, err, "got a label")
		}
	}
}

func TestFailure(t *testing.T) {
	_, err := run(t, t.Context(), "play-failure")
	if err == nil || !strings.Contains(err.Error(), "there is no paper") {
		t.Errorf("error %v, want one with the program's words", err)
	}
	if _, err := Run(t.Context(), "", "no-such-program"); err == nil {
		t.Error("no error, although there is no such program")
	}
}

func TestStuck(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
	defer cancel()
	if _, err := run(t, ctx, "play-stuck"); err == nil {
		t.Error("no error, although the program didn't end")
	}
}
