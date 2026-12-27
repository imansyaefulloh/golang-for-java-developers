package runner

import (
	"strings"
	"testing"
	"time"

	"github.com/imansyaefulloh/golang-for-java-developers/server/internal/job"
)

const endless = "package main\n\nimport \"fmt\"\n\nfunc main() { fmt.Println(\"before\"); for {} }"

func TestTimeLimit(t *testing.T) {
	space := workspace(t)
	space.Time = 3 * time.Second
	start := time.Now()
	got, err := space.Execute(t.Context(), golang("main.go", endless))
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != job.Timeout || got.ExitCode != nil || got.Stdout != "before\n" || got.Truncated {
		t.Errorf("Execute() = %+v, want a timeout with the output so far", got)
	}
	if took := time.Since(start); took > space.Time+2*time.Second {
		t.Errorf("stopping took until %s", took)
	}
}

func TestTimeLimitIncludesCompilation(t *testing.T) {
	space := workspace(t)
	space.Time = 20 * time.Millisecond
	got, err := space.Execute(t.Context(), java("Main.java", "public class Main { public static void main(String[] a) {} }"))
	if err != nil || got.Status != job.Timeout {
		t.Errorf("Execute() = %+v, %v, want a timeout", got, err)
	}
}

func TestOutputLimit(t *testing.T) {
	tests := map[string]struct {
		code      string
		truncated bool
		size      int
	}{
		"exactly at the limit": {`fmt.Print(strings.Repeat("x", 65536))`, false, 65536},
		"one byte more":        {`fmt.Print(strings.Repeat("x", 65537))`, true, 65536},
		"both kinds together": {`fmt.Print(strings.Repeat("x", 40000)); time.Sleep(200 * time.Millisecond)
			fmt.Fprint(os.Stderr, strings.Repeat("y", 40000)); select {}`, true, 65536},
		"without end": {`for { fmt.Println("again") }`, true, 65536},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := workspace(t).Execute(t.Context(), golang("main.go",
				"package main\n\nimport (\n\"fmt\"\n\"os\"\n\"strings\"\n\"time\"\n)\n\nvar _, _, _ = os.Args, strings.Repeat, time.Now\n\nfunc main() { "+test.code+" }"))
			if err != nil {
				t.Fatal(err)
			}
			if size := len(got.Stdout) + len(got.Stderr); got.Truncated != test.truncated || size != test.size {
				t.Errorf("truncated = %t with %d bytes, want %t with %d", got.Truncated, size, test.truncated, test.size)
			}
			if test.truncated && (got.Status != job.RuntimeError || got.ExitCode != nil) {
				t.Errorf("status = %s, exit code = %v, want a stopped program", got.Status, got.ExitCode)
			}
		})
	}
}

func TestOutputIsCutBetweenLetters(t *testing.T) {
	got, err := workspace(t).Execute(t.Context(), golang("main.go",
		"package main\n\nimport (\n\"fmt\"\n\"strings\"\n)\n\nfunc main() { fmt.Print(\"x\" + strings.Repeat(\"é\", 40000)) }"))
	if err != nil || !got.Truncated || strings.ContainsRune(got.Stdout, '\uFFFD') || len(got.Stdout) != 65535 {
		t.Errorf("%d bytes, truncated = %t, %v", len(got.Stdout), got.Truncated, err)
	}
}

func TestMemoryLimit(t *testing.T) {
	space := workspace(t)
	space.MemoryUsed = func() int64 { return maxMemory + 1 }
	got, err := space.Execute(t.Context(), golang("main.go", endless))
	if err != nil || got.Status != job.MemoryLimit || got.ExitCode != nil {
		t.Errorf("Execute() = %+v, %v, want a memory limit", got, err)
	}
}

func TestJavaRunsOutOfMemory(t *testing.T) {
	got, err := workspace(t).Execute(t.Context(), java("Main.java",
		`public class Main { public static void main(String[] a) { var all = new java.util.ArrayList<byte[]>(); while (true) all.add(new byte[10_000_000]); } }`))
	if err != nil || got.Status != job.MemoryLimit || !strings.Contains(got.Stderr, "OutOfMemoryError") {
		t.Errorf("Execute() = %+v, %v, want a memory limit", got, err)
	}
}

func TestMemoryUsedCountsDataAndFilesInMemory(t *testing.T) {
	info := "MemTotal:  524288 kB\nMemFree:  222000 kB\nCached:  170000 kB\nAnonPages:  1000 kB\nMapped:  170000 kB\nShmem:  24 kB\n"
	if got := memoryUsed(info); got != 1024<<10 {
		t.Errorf("memoryUsed() = %d, want %d", got, 1024<<10)
	}
}
