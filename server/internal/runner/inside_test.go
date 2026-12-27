package runner

import (
	"os"
	"slices"
	"testing"
)

func TestOnlyGVisorsKernelCounts(t *testing.T) {
	for release, want := range map[string]bool{
		"4.19.0-gvisor": true, "4.19.0-gvisor\n": true, "7.0.0-generic": false, "": false, "gvisor-7.0": false,
	} {
		if got := isGVisor(release); got != want {
			t.Errorf("isGVisor(%q) = %t, want %t", release, got, want)
		}
	}
}

func TestSeparatedKeepsTheCommandWhole(t *testing.T) {
	program := []string{"java", "-cp", "/tmp/out", "Main"}
	got := separated(program)
	if !slices.Equal(got[len(got)-len(program):], program) {
		t.Errorf("separated() = %q, which doesn't end in %q", got, program)
	}
	for _, needed := range []string{"--user", "--net", "--pid", "--mount", "--ipc", "--mount-proc", "--kill-child"} {
		if !slices.Contains(got, needed) {
			t.Errorf("separated() = %q, without %s", got, needed)
		}
	}
}

func TestSecretIsRequired(t *testing.T) {
	if os.Getenv("RUNNER_SECRET") != "" {
		t.Skip("this would restart the test")
	}
	if secret, err := TakeSecret(); err == nil {
		t.Errorf("TakeSecret() = %q, want an error", secret)
	}
}
