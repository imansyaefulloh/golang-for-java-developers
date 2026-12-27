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
		"one Java file":           {Language: Java, Files: files("Main.java")},
		"one Go file":             {Language: Go, Files: files("main.go")},
		"Java files in a folder":  {Language: Java, Files: files("Main.java", "bank/Account.java")},
		"Go files in a folder":    {Language: Go, Files: files("main.go", "bank/account.go", "bank/account_test.go")},
		"same name in two places": {Language: Go, Files: files("main.go", "bank/main.go")},
		"most files allowed":      {Language: Go, Files: numbered(MaxFiles)},
		"Java tests":              {Language: Java, Mode: Tests, Files: files("Account.java", "AccountTest.java")},
		"Go tests":                {Language: Go, Mode: Tests, Files: files("account.go", "account_test.go")},
		"largest size allowed":    {Language: Go, Files: sized(MaxSource)},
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
		"no language":                    {Job{Language: "", Files: files("main.go")}, ErrInvalid},
		"unknown language":               {Job{Language: "python", Files: files("main.py")}, ErrInvalid},
		"language in capitals":           {Job{Language: "GO", Files: files("main.go")}, ErrInvalid},
		"no files":                       {Job{Language: Go, Files: nil}, ErrInvalid},
		"too many files":                 {Job{Language: Go, Files: numbered(MaxFiles + 1)}, ErrInvalid},
		"too large":                      {Job{Language: Go, Files: sized(MaxSource + 1)}, ErrTooLarge},
		"duplicate path":                 {Job{Language: Go, Files: files("main.go", "main.go")}, ErrInvalid},
		"no Java main file":              {Job{Language: Java, Files: files("Other.java")}, ErrInvalid},
		"no Go main file":                {Job{Language: Go, Files: files("other.go")}, ErrInvalid},
		"main file only in a folder":     {Job{Language: Go, Files: files("bank/main.go")}, ErrInvalid},
		"Go file in a Java job":          {Job{Language: Java, Files: files("Main.java", "main.go")}, ErrInvalid},
		"unknown mode":                   {Job{Language: Go, Mode: "shell", Files: files("main.go")}, ErrInvalid},
		"tests without a test file":      {Job{Language: Go, Mode: Tests, Files: files("main.go")}, ErrInvalid},
		"tests only in a folder":         {Job{Language: Go, Mode: Tests, Files: files("main.go", "bank/account_test.go")}, ErrInvalid},
		"Java tests without a test file": {Job{Language: Java, Mode: Tests, Files: files("Main.java")}, ErrInvalid},
		"Java file in a Go job":          {Job{Language: Go, Files: files("main.go", "Main.java")}, ErrInvalid},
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
			job := Job{Language: Go, Files: files("main.go", path)}
			if err := job.Check(); !errors.Is(err, ErrInvalid) {
				t.Errorf("Check() with path %q = %v, want %v", path, err, ErrInvalid)
			}
		})
	}
}

func TestCommandsComeFromTheLanguage(t *testing.T) {
	java := Job{Language: Java, Files: []File{
		{Path: "Main.java", Content: "-version"},
		{Path: "bank/Account.java", Content: "; rm -rf /"},
	}}
	compile, run := java.Commands("/tmp/out", "/junit.jar")
	if want := []string{"javac", "-d", "/tmp/out", "Main.java", "bank/Account.java"}; !slices.Equal(compile, want) {
		t.Errorf("Java compile command = %q, want %q", compile, want)
	}
	if want := []string{"java", "-XX:+UseSerialGC", "-XX:TieredStopAtLevel=1", "-Xmx256m", "-cp", "/tmp/out", "Main"}; !slices.Equal(run, want) {
		t.Errorf("Java run command = %q, want %q", run, want)
	}

	compile, run = Job{Language: Go, Files: files("main.go", "bank/account.go")}.Commands("/tmp/out", "/junit.jar")
	if want := []string{"go", "build", "-o", "/tmp/out/program", "."}; !slices.Equal(compile, want) {
		t.Errorf("Go compile command = %q, want %q", compile, want)
	}
	if want := []string{"/tmp/out/program"}; !slices.Equal(run, want) {
		t.Errorf("Go run command = %q, want %q", run, want)
	}
}

func TestCommandsForTests(t *testing.T) {
	compile, run := Job{Language: Java, Mode: Tests, Files: files("Account.java", "AccountTest.java")}.Commands("/tmp/out", "/junit.jar")
	if want := []string{"javac", "-d", "/tmp/out", "-cp", "/junit.jar", "Account.java", "AccountTest.java"}; !slices.Equal(compile, want) {
		t.Errorf("Java compile command = %q, want %q", compile, want)
	}
	if got := strings.Join(run, " "); !strings.HasSuffix(got, "-Xmx256m -jar /junit.jar execute --class-path /tmp/out --scan-class-path --include-engine junit-jupiter --disable-banner --disable-ansi-colors") {
		t.Errorf("Java run command = %q", got)
	}

	compile, run = Job{Language: Go, Mode: Tests, Files: files("account.go", "account_test.go")}.Commands("/tmp/out", "")
	if want := []string{"go", "test", "-c", "-vet=off", "-o", "/tmp/out/program", "."}; !slices.Equal(compile, want) {
		t.Errorf("Go compile command = %q, want %q", compile, want)
	}
	if want := []string{"/tmp/out/program", "-test.v"}; !slices.Equal(run, want) {
		t.Errorf("Go run command = %q, want %q", run, want)
	}
}
