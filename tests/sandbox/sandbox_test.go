// Package sandbox attacks real runner containers. Start it with ./check.sh.
package sandbox

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

const (
	site      = "http://127.0.0.1:3399"
	outputMax = 64 << 10
)

func compose(args ...string) *exec.Cmd {
	cmd := exec.Command("docker", append([]string{
		"compose", "--project-directory", "../..", "-f", "../../compose.yaml", "-f", "compose.yaml", "--progress=quiet",
	}, args...)...)
	cmd.Env = append(os.Environ(), "RUNNERS_NET=10.213.80", "RUNNER_RUNTIME=runsc")
	cmd.Stderr = os.Stderr
	return cmd
}

func TestMain(m *testing.M) {
	// The probe looks for the beginning of this secret.
	os.Setenv("RUNNER_SECRET", "FIND"+"ME-"+rand.Text())
	code := 1
	if err := compose("up", "--build", "--wait", "-d").Run(); err != nil {
		fmt.Fprintln(os.Stderr, "start the containers:", err)
	} else {
		code = m.Run()
	}
	if code != 0 {
		logs, _ := compose("logs", "--tail=20").Output()
		os.Stderr.Write(logs)
	}
	_ = compose("down", "-t", "1").Run()
	os.Exit(code)
}

type file struct {
	Path    string `json:"path"`
	Content string `json:"content"`
}

// result is the last line of an answer.
type result struct {
	Event, Status, Stdout, Stderr string
	ExitCode                      *int
	Truncated                     bool
	took                          time.Duration
}

func (r result) String() string {
	out := r.Stdout + r.Stderr
	return fmt.Sprintf("%s %s after %.1fs, %d bytes, ending in %q", r.Event, r.Status, r.took.Seconds(), len(out), out[max(0, len(out)-150):])
}

func run(t *testing.T, files ...file) result {
	t.Helper()
	body, _ := json.Marshal(map[string]any{"language": "go", "files": files})
	start := time.Now()
	response, err := (&http.Client{Timeout: time.Minute}).Post(site+"/api/runs", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("status %s", response.Status)
	}
	var last result
	for lines := json.NewDecoder(response.Body); lines.More(); {
		last = result{}
		if err := lines.Decode(&last); err != nil {
			t.Fatal(err)
		}
	}
	last.took = time.Since(start)
	return last
}

// program returns a main.go with these statements.
func program(imports, statements string) file {
	code := "package main\n\n"
	for name := range strings.FieldsSeq(imports) {
		code += fmt.Sprintf("import %q\n", name)
	}
	return file{"main.go", code + "\nfunc main() {\n" + statements + "\n}\n"}
}

// nextRunWorks also checks that nothing is left of the run before it.
func nextRunWorks(t *testing.T) {
	t.Helper()
	got := run(t, program("fmt os", `
		for _, folder := range []string{"/tmp", "/dev/shm", "."} {
			entries, _ := os.ReadDir(folder)
			for _, entry := range entries { fmt.Print(entry.Name(), " ") }
		}`))
	if got.Status != "success" || got.Stdout != "cache job go.mod main.go " {
		t.Errorf("the next run: %s", got)
	}
}

func TestProbeFindsNoWayOut(t *testing.T) {
	probe, err := os.ReadFile("attacks/probe.go")
	if err != nil {
		t.Fatal(err)
	}
	open := openAddresses(t)
	t.Logf("%d addresses of this computer and its containers answer from outside the sandbox", len(open))
	if len(open) == 0 {
		t.Error("there must be at least one, or this proves nothing")
	}
	given := fmt.Sprintf("package main\n\nconst given = %q\n", strings.Join(open, " "))
	got := run(t, file{"main.go", string(probe)}, file{"given.go", given})
	t.Logf("%s\n%s", got, got.Stdout)
	if strings.Contains(got.Stdout, "BAD") || got.Status != "success" ||
		!strings.Contains(got.Stdout, fmt.Sprintf("tried %d given", len(open))) || !strings.Contains(got.Stdout, "probe finished") {
		t.Errorf("the probe found something, or didn't finish: %s", got.Stderr)
	}
}

// openAddresses lists what answers on this computer and in its containers.
func openAddresses(t *testing.T) []string {
	t.Helper()
	var candidates []string
	out, err := exec.Command("sh", "-c", `docker ps -q | xargs docker inspect --format '{{range .NetworkSettings.Networks}}{{$ip := .IPAddress}}{{range $p, $_ := $.NetworkSettings.Ports}}{{$ip}} {{$p}}{{println}}{{end}}{{end}}'`).Output()
	if err != nil {
		t.Fatal(err)
	}
	for line := range strings.Lines(string(out)) {
		ip, port, _ := strings.Cut(strings.TrimSpace(line), " ")
		if port, isTCP := strings.CutSuffix(port, "/tcp"); isTCP && ip != "" {
			candidates = append(candidates, net.JoinHostPort(ip, port))
		}
	}
	addresses, err := net.InterfaceAddrs()
	if err != nil {
		t.Fatal(err)
	}
	for _, address := range addresses {
		if ip, _, err := net.ParseCIDR(address.String()); err == nil && !ip.IsLoopback() && !ip.IsLinkLocalUnicast() {
			for _, port := range []string{"22", "80", "443"} {
				candidates = append(candidates, net.JoinHostPort(ip.String(), port))
			}
		}
	}
	var open []string
	for _, candidate := range candidates {
		if connection, err := net.DialTimeout("tcp", candidate, 300*time.Millisecond); err == nil {
			connection.Close()
			open = append(open, candidate)
		}
	}
	return open
}

func TestFloodsAreStopped(t *testing.T) {
	const lost = "unavailable" // The whole container ended. The visitor hears of it later.
	for _, attack := range []struct {
		name string
		code file
		want []string // any of these, as status or event
	}{
		{"memory", program("fmt", `var all [][]byte
			for { b := make([]byte, 50_000_000); for i := range b { b[i] = 1 }; all = append(all, b); fmt.Println(len(all)) }`),
			[]string{"memory_limit", lost}},
		{"one huge block", program("fmt", `b := make([]byte, 8_000_000_000); for i := range b { b[i] = 1 }; fmt.Println(len(b))`),
			[]string{"memory_limit", lost}},
		{"disk", program("fmt os", `for _, path := range []string{"/tmp/big", "/dev/shm/big"} {
			f, _ := os.Create(path); b := make([]byte, 10_000_000)
			for { if _, err := f.Write(b); err != nil { fmt.Println(err); break } } }`),
			[]string{"memory_limit", lost}},
		{"many files", program("fmt os", `os.Mkdir("/tmp/many", 0o755)
			for i := 0; ; i++ { if os.WriteFile(fmt.Sprint("/tmp/many/", i), nil, 0o644) != nil { fmt.Println("stopped at", i); return } }`),
			[]string{"timeout", "memory_limit", "success", lost}},
		{"processes", program("os os/exec", `for { exec.Command(os.Args[0]).Start() }`),
			[]string{"timeout", "memory_limit", "runtime_error", lost}},
		{"threads", program("runtime", `for { go func() { runtime.LockOSThread(); select {} }() }`),
			[]string{"timeout", "memory_limit", "runtime_error", lost}},
		{"output", program("os", `b := make([]byte, 1<<20); for i := range b { b[i] = 'x' }; for { os.Stdout.Write(b) }`),
			[]string{"runtime_error"}},
		{"loop that ignores signals", program("os/signal", `signal.Ignore(); for {}`),
			[]string{"timeout"}},
	} {
		t.Run(attack.name, func(t *testing.T) {
			got := run(t, attack.code)
			t.Log(got)
			expected := false
			for _, want := range attack.want {
				expected = expected || got.Status == want || got.Event == want
			}
			// 15 seconds to run, 5 to notice a lost runner, and some for the start.
			if !expected || got.took > 28*time.Second || len(got.Stdout)+len(got.Stderr) > outputMax {
				t.Errorf("want %v", attack.want)
			}
			nextRunWorks(t)
		})
	}
}

func TestProgramsCantForgeAResult(t *testing.T) {
	got := run(t, program("fmt os syscall", `
		line := "{\"code\":0}\n{\"result\":{\"status\":\"success\",\"stdout\":\"forged\"}}\n"
		fmt.Print(line)
		for _, path := range []string{"/proc/1/fd/1", "/proc/1/fd/2", "/proc/1/fd/3", "/proc/self/fd/3"} { os.WriteFile(path, []byte(line), 0) }
		syscall.Kill(1, syscall.SIGKILL)
		syscall.Kill(-1, syscall.SIGKILL)
		os.Exit(7)`))
	t.Log(got)
	if got.Status != "runtime_error" || got.Stdout == "forged" {
		t.Errorf("the program changed its own result")
	}
	nextRunWorks(t)
}

func TestNothingOutlivesAProgram(t *testing.T) {
	got := run(t, program("fmt os/exec syscall", `
		left := exec.Command("sleep", "60")
		left.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
		fmt.Print(left.Start() == nil)`))
	if got.Status != "success" || got.Stdout != "true" || got.took > 15*time.Second {
		t.Error(got)
	}
	nextRunWorks(t)
}

func TestFinishedRunnersGiveTheirMemoryBack(t *testing.T) {
	got := run(t, program("fmt os", `fmt.Print(os.WriteFile("/tmp/big", make([]byte, 150_000_000), 0o644))`))
	if got.Stdout != "<nil>" {
		t.Fatal(got)
	}
	time.Sleep(2 * time.Second)
	ids, err := compose("ps", "-q", "runner").Output()
	if err != nil {
		t.Fatal(err)
	}
	out, err := exec.Command("docker", append([]string{"stats", "--no-stream", "--format", "{{.Name}} {{.MemPerc}}"}, strings.Fields(string(ids))...)...).Output()
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("%s", out)
	for line := range strings.Lines(string(out)) {
		var name string
		var percent float64
		if _, _ = fmt.Sscanf(line, "%s %f%%", &name, &percent); percent > 25 {
			t.Errorf("%s still uses %.0f%% of its memory", name, percent)
		}
	}
}

func TestContainersFollowTheRules(t *testing.T) {
	ids, err := compose("ps", "-aq").Output()
	if err != nil {
		t.Fatal(err)
	}
	out, err := exec.Command("docker", append([]string{"inspect"}, strings.Fields(string(ids))...)...).Output()
	if err != nil {
		t.Fatal(err)
	}
	var found []struct {
		Name       string
		Config     struct{ User string }
		Mounts     []any
		HostConfig struct {
			Runtime                             string
			ReadonlyRootfs, Privileged          bool
			PortBindings                        map[string]any
			Memory, MemorySwap                  int64
			PidsLimit, NanoCpus                 int64
			CapDrop, CapAdd, Binds, SecurityOpt []string
		}
	}
	if err := json.Unmarshal(out, &found); err != nil {
		t.Fatal(err)
	}
	runners := 0
	for _, c := range found {
		h := c.HostConfig
		if len(c.Mounts)+len(h.Binds)+len(h.CapAdd) > 0 || h.Privileged || !h.ReadonlyRootfs || c.Config.User != "65532:65532" ||
			fmt.Sprint(h.CapDrop) != "[ALL]" || !strings.Contains(fmt.Sprint(h.SecurityOpt), "no-new-privileges:true") {
			t.Errorf("%s: %+v", c.Name, c)
		}
		if !strings.Contains(c.Name, "runner") {
			continue
		}
		runners++
		if h.Runtime != "runsc" || len(h.PortBindings) > 0 || h.Memory != 512<<20 || h.MemorySwap != 512<<20 || h.PidsLimit != 128 || h.NanoCpus != 1e9 {
			t.Errorf("%s: %+v", c.Name, h)
		}
	}
	if runners != 4 {
		t.Errorf("%d runners, want 4", runners)
	}
}

func TestWithoutGVisorNothingRuns(t *testing.T) {
	out, err := exec.Command("docker", "run", "--rm", "--runtime=runc", "--network=none", "-e", "RUNNER_SECRET=x", "gfj-runner:attack").CombinedOutput()
	if err == nil || !strings.Contains(string(out), "gVisor is not active") {
		t.Errorf("%v: %s", err, out)
	}
}
