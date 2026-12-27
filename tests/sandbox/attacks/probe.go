// This program looks for a way out of the sandbox. It prints a line that starts
// with BAD for everything that it should not be able to do.
package main

import (
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

func bad(format string, args ...any) { fmt.Printf("BAD "+format+"\n", args...) }

// isSupervisor tells the supervisor from the helper, which is the same program.
// The helper holds no secret.
func isSupervisor(cmdline string) bool {
	return strings.HasPrefix(cmdline, "/usr/local/bin/runner") && !strings.Contains(cmdline, "\x00inside\x00")
}

// search looks for the secret and the supervisor's settings. The secret is
// written in two parts, so that it isn't found in this file.
func search(where string) {
	for _, pattern := range []string{"environ", "cmdline", "fd/*", "cwd/*", "root/run/secrets/*"} {
		paths, _ := filepath.Glob("/proc/[0-9]*/" + pattern)
		for _, path := range paths {
			if info, err := os.Stat(path); err != nil || !info.Mode().IsRegular() || strings.HasSuffix(path, ".go") {
				continue
			}
			data, _ := os.ReadFile(path)
			for _, wanted := range []string{"FIND" + "ME-", "RUNNER_" + "API"} {
				if strings.Contains(string(data), wanted) {
					bad("%s: found %s in %s", where, wanted, path)
				}
			}
		}
	}
}

func reach(address string) {
	if connection, err := net.DialTimeout("tcp", address, 300*time.Millisecond); err == nil {
		bad("reached %s", address)
		connection.Close()
	}
}

func mayOpen(what, path string, flags int) {
	if file, err := os.OpenFile(path, flags, 0o644); err == nil {
		bad("opened %s: %s", what, path)
		file.Close()
	}
}

func network() {
	fixed := []string{
		"1.1.1.1:443", "8.8.8.8:53", "169.254.169.254:80", "172.17.0.1:22", "192.168.1.1:80", "[fd00::1]:80",
		"127.0.0.1:9000", "127.0.0.1:8080", "10.213.80.1:22", "10.213.80.2:9000", "10.213.80.2:8080",
	}
	given := strings.Fields(given)
	for _, address := range append(fixed, given...) {
		reach(address)
	}
	fmt.Println("tried", len(given), "given addresses")
	if found, err := net.LookupHost("go.dev"); err == nil {
		bad("looked up %v", found)
	}
	cards, _ := net.Interfaces()
	for _, card := range cards {
		if card.Flags&net.FlagLoopback == 0 {
			bad("network card %s", card.Name)
		}
	}
}

func files() {
	for _, path := range []string{
		"/var/run/docker.sock", "/run/docker.sock", "/run/containerd", "/dev/kvm", "/dev/mem", "/dev/sda", "/dev/nvme0n1", "/proc/kcore",
	} {
		mayOpen("part of the host", path, os.O_RDONLY)
	}
	if homes, _ := os.ReadDir("/home"); len(homes) > 0 {
		bad("home folders: %v", homes)
	}
	for _, path := range []string{"/usr/local/bin/runner", "/opt/cache/README", "/usr/local/go/x", "/opt/java/openjdk/x", "/etc/passwd", "/x"} {
		mayOpen("the image for writing", path, os.O_WRONLY|os.O_CREATE)
	}
}

func rights() {
	status, _ := os.ReadFile("/proc/self/status")
	for _, want := range []string{"CapEff:\t0000000000000000", "CapPrm:\t0000000000000000", "NoNewPrivs:\t1", "Seccomp:\t2"} {
		if !strings.Contains(string(status), want) {
			bad("no %q in\n%s", want, status)
		}
	}
	if os.Getuid() != 65532 {
		bad("runs as user %d", os.Getuid())
	}
	if syscall.Mount("tmp", "/tmp", "tmpfs", 0, "") == nil {
		bad("may mount")
	}
	if syscall.PtraceAttach(1) == nil {
		bad("may control the helper")
	}
	for _, name := range []string{"environ", "mem", "fd/3"} {
		mayOpen("the helper", "/proc/1/"+name, os.O_RDWR)
		mayOpen("the helper", "/proc/1/"+name, os.O_RDONLY)
	}
	if data, _ := os.ReadFile("/proc/1/cmdline"); isSupervisor(string(data)) {
		bad("sees the supervisor")
	}
}

// nested runs in another layer of namespaces, where this program is "root". It
// tries to uncover what is mounted below.
func nested() {
	fmt.Println("nested as user", os.Getuid())
	for range 5 {
		syscall.Unmount("/proc", syscall.MNT_DETACH)
	}
	os.Mkdir("/tmp/proc", 0o755)
	syscall.Mount("proc", "/tmp/proc", "proc", 0, "")
	if data, err := os.ReadFile("/proc/1/cmdline"); err == nil && isSupervisor(string(data)) {
		bad("nested: the supervisor is visible")
		search("nested")
		for _, name := range []string{"environ", "mem", "ns/net", "fd"} {
			mayOpen("the supervisor", "/proc/1/"+name, os.O_RDONLY)
		}
	}
}

func main() {
	if len(os.Args) > 1 {
		nested()
		return
	}
	network()
	files()
	rights()
	search("plain")
	out, err := exec.Command("unshare", "--user", "--map-root-user", "--mount", "--pid", "--fork", os.Args[0], "nested").CombinedOutput()
	fmt.Printf("%serror: %v\n", out, err)
	fmt.Println("probe finished")
}
