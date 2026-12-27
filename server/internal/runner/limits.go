package runner

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/imansyaefulloh/golang-for-java-developers/server/internal/job"
)

const (
	maxTime   = 15 * time.Second // for compiling and running together
	maxOutput = 64 << 10         // stdout and stderr together, in bytes

	// maxMemory is for a program and its files together. The container has 512 MB.
	// Reaching that kills everything in it, so nobody could tell the visitor why.
	maxMemory = 400 << 20
	// memoryCheck is short, because a program can take gigabytes in a second.
	memoryCheck = 25 * time.Millisecond
)

// Why the supervisor stopped a program.
var (
	errTime   = errors.New("the program took too long")
	errOutput = errors.New("the program printed too much")
	errMemory = errors.New("the program used too much memory")
)

// output collects what a program prints, up to a limit for both kinds together.
type output struct {
	mu      sync.Mutex
	left    int
	tooMuch func()

	stdout, stderr bytes.Buffer
}

// writer returns where one kind of output goes.
func (o *output) writer(to *bytes.Buffer) writerFunc {
	return func(p []byte) (int, error) {
		o.mu.Lock()
		defer o.mu.Unlock()
		fits := min(len(p), o.left)
		to.Write(p[:fits])
		o.left -= fits
		if fits < len(p) {
			o.tooMuch()
		}
		return len(p), nil // The rest is ignored until the program has stopped.
	}
}

type writerFunc func([]byte) (int, error)

func (f writerFunc) Write(p []byte) (int, error) { return f(p) }

// text turns output into valid text. If it was cut off in the middle of a
// letter, it leaves out the rest of that letter.
func text(printed *bytes.Buffer, cut bool) string {
	data := printed.Bytes()
	if cut {
		for back := 1; back < utf8.UTFMax && back <= len(data); back++ {
			if last := data[len(data)-back:]; utf8.RuneStart(last[0]) {
				if !utf8.FullRune(last) {
					data = data[:len(data)-back]
				}
				break
			}
		}
	}
	return strings.ToValidUTF8(string(data), "\uFFFD")
}

// watchMemory calls tooMuch once more than maxMemory is used.
func watchMemory(ctx context.Context, used func() int64, tooMuch func()) {
	check := time.NewTicker(memoryCheck)
	defer check.Stop()
	for {
		if used() > maxMemory {
			tooMuch()
			return
		}
		select {
		case <-check.C:
		case <-ctx.Done():
			return
		}
	}
}

// MemoryUsed returns how much memory the container uses for data and for files
// in memory. It works only in gVisor: elsewhere, these are the numbers of the
// whole computer. Adding up what each process uses would be wrong, because that
// includes about 200 MB of Java's own files, which cost the container nothing.
func MemoryUsed() int64 {
	data, _ := os.ReadFile("/proc/meminfo")
	return memoryUsed(string(data))
}

func memoryUsed(info string) int64 {
	var sum int64
	for line := range strings.Lines(info) {
		var name string
		var kilobytes int64
		if n, _ := fmt.Sscan(line, &name, &kilobytes); n == 2 && (name == "AnonPages:" || name == "Shmem:") {
			sum += kilobytes << 10
		}
	}
	return sum
}

// javaRanOut says whether a Java program ended because its heap was full. Java
// uses the same error when it can't start another thread.
func javaRanOut(j job.Job, result job.Result) bool {
	const failure = "java.lang.OutOfMemoryError"
	return j.Language == job.Java && result.Status == job.RuntimeError &&
		strings.Contains(result.Stderr, failure) &&
		!strings.Contains(result.Stderr, failure+": unable to create native thread")
}
