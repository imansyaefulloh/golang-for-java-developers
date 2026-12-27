package job

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
)

func files(paths ...string) []File {
	var all []File
	for _, path := range paths {
		all = append(all, File{Path: path, Content: "x"})
	}
	return all
}

// numbered returns a main file and enough others to make count files.
func numbered(count int) []File {
	all := files("main.go")
	for i := 1; i < count; i++ {
		all = append(all, File{Path: fmt.Sprintf("file%d.go", i)})
	}
	return all
}

// sized returns a main file whose path and content take size bytes together.
func sized(size int) []File {
	return []File{{Path: "main.go", Content: strings.Repeat("x", size-len("main.go"))}}
}

func TestCheckAcceptsValidJobs(t *testing.T) {
	tests := map[string]Job{
		"one Java file":           {Java, files("Main.java")},
		"one Go file":             {Go, files("main.go")},
		"Java files in a folder":  {Java, files("Main.java", "bank/Account.java")},
		"Go files in a folder":    {Go, files("main.go", "bank/account.go", "bank/account_test.go")},
		"same name in two places": {Go, files("main.go", "bank/main.go")},
		"most files allowed":      {Go, numbered(MaxFiles)},
		"largest size allowed":    {Go, sized(MaxSource)},
	}
	for name, job := range tests {
		t.Run(name, func(t *testing.T) {
			if err := job.Check(); err != nil {
				t.Errorf("Check() = %v, want no error", err)
			}
		})
	}
}

func TestCheckRefusesInvalidJobs(t *testing.T) {
	tests := map[string]struct {
		job  Job
		want error
	}{
		"no language":                {Job{"", files("main.go")}, ErrInvalid},
		"unknown language":           {Job{"python", files("main.py")}, ErrInvalid},
		"language in capitals":       {Job{"GO", files("main.go")}, ErrInvalid},
		"no files":                   {Job{Go, nil}, ErrInvalid},
		"too many files":             {Job{Go, numbered(MaxFiles + 1)}, ErrInvalid},
		"too large":                  {Job{Go, sized(MaxSource + 1)}, ErrTooLarge},
		"duplicate path":             {Job{Go, files("main.go", "main.go")}, ErrInvalid},
		"no Java main file":          {Job{Java, files("Other.java")}, ErrInvalid},
		"no Go main file":            {Job{Go, files("other.go")}, ErrInvalid},
		"main file only in a folder": {Job{Go, files("bank/main.go")}, ErrInvalid},
		"Go file in a Java job":      {Job{Java, files("Main.java", "main.go")}, ErrInvalid},
		"Java file in a Go job":      {Job{Go, files("main.go", "Main.java")}, ErrInvalid},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			if err := test.job.Check(); !errors.Is(err, test.want) {
				t.Errorf("Check() = %v, want %v", err, test.want)
			}
		})
	}
}

func TestCheckRefusesUnsafePaths(t *testing.T) {
	paths := []string{
		"", ".", "..", "../x.go", "/x.go", "/etc/passwd", "./x.go", "a//x.go", "a/../x.go", "a/b/x.go",
		"a/", ".x.go", ".hidden/x.go", "-x.go", "-a/x.go", "@x.go", `a\x.go`, "x y.go", "x.go\n", "x\x00.go",
		"X.go", "Bank/x.go", "my_bank/x.go", "é.go", "x.txt", "x.go.txt", "go.mod", "x", "x.GO",
	}
	for _, path := range paths {
		t.Run(path, func(t *testing.T) {
			job := Job{Go, files("main.go", path)}
			if err := job.Check(); !errors.Is(err, ErrInvalid) {
				t.Errorf("Check() with path %q = %v, want %v", path, err, ErrInvalid)
			}
		})
	}
}

func TestCommandsComeFromTheLanguage(t *testing.T) {
	java := Job{Java, []File{
		{Path: "Main.java", Content: "-version"},
		{Path: "bank/Account.java", Content: "; rm -rf /"},
	}}
	compile, run := java.Commands("/tmp/out")
	if want := []string{"javac", "-d", "/tmp/out", "Main.java", "bank/Account.java"}; !slices.Equal(compile, want) {
		t.Errorf("Java compile command = %q, want %q", compile, want)
	}
	if want := []string{"java", "-XX:+UseSerialGC", "-XX:TieredStopAtLevel=1", "-Xmx256m", "-cp", "/tmp/out", "Main"}; !slices.Equal(run, want) {
		t.Errorf("Java run command = %q, want %q", run, want)
	}

	compile, run = Job{Go, files("main.go", "bank/account.go")}.Commands("/tmp/out")
	if want := []string{"go", "build", "-o", "/tmp/out/program", "."}; !slices.Equal(compile, want) {
		t.Errorf("Go compile command = %q, want %q", compile, want)
	}
	if want := []string{"/tmp/out/program"}; !slices.Equal(run, want) {
		t.Errorf("Go run command = %q, want %q", run, want)
	}
}
