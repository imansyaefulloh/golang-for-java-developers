package main

import (
	"context"
	"io"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/imansyaefulloh/golang-for-java-developers/server/internal/job"
	"github.com/imansyaefulloh/golang-for-java-developers/server/internal/queue"
)

func listen(t *testing.T) net.Listener {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	return listener
}

func request(t *testing.T, method, url, body string) (int, string) {
	t.Helper()
	r, _ := http.NewRequestWithContext(t.Context(), method, url, strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	response, err := http.DefaultClient.Do(r)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	data, _ := io.ReadAll(response.Body)
	return response.StatusCode, string(data)
}

func TestServe(t *testing.T) {
	visitors, runners := listen(t), listen(t)
	site, desk := "http://"+visitors.Addr().String(), "http://"+runners.Addr().String()
	ctx, stop := context.WithCancel(t.Context())
	stopped := make(chan error, 1)
	go func() {
		stopped <- serve(ctx, visitors, runners, settings{secret: "secret", runsPerVisitor: 20}, slog.New(slog.DiscardHandler))
	}()

	if err := checkHealth(site); err != nil {
		t.Errorf("checkHealth() = %v", err)
	}
	if status, _ := request(t, "POST", site+"/claim", ""); status != http.StatusNotFound {
		t.Errorf("visitors can reach the runners' side: %d", status)
	}
	if status, _ := request(t, "POST", desk+"/api/runs", "{}"); status != http.StatusNotFound {
		t.Errorf("runners can reach the visitors' side: %d", status)
	}

	go func() {
		client := &queue.Client{URL: desk, Secret: "secret"}
		if claim, err := client.Claim(ctx, "one"); err == nil && claim != nil {
			_ = client.Report(ctx, claim).Finish(job.Result{Status: job.Success, Stdout: "hi"})
		}
	}()
	_, body := request(t, "POST", site+"/api/runs", `{"language":"go","files":[{"path":"main.go","content":"x"}]}`)
	if !strings.Contains(body, `"stdout":"hi"`) {
		t.Errorf("run = %s", body)
	}

	stop()
	select {
	case err := <-stopped:
		if err != nil {
			t.Errorf("serve() = %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Error("the server didn't stop")
	}
	if checkHealth(site) == nil {
		t.Error("checkHealth() of a stopped server = no error")
	}
}

func TestOffSwitch(t *testing.T) {
	t.Setenv("RUNNER_SECRET", "x")
	for value, off := range map[string]bool{"": false, "on": false, "off": true} {
		t.Setenv("API_RUNS", value)
		if got, err := readSettings(); err != nil || got.runsOff != off {
			t.Errorf("API_RUNS=%q: off = %t, %v", value, got.runsOff, err)
		}
	}
	t.Setenv("API_RUNS", "OFF!")
	if _, err := readSettings(); err == nil {
		t.Error("an unclear value was accepted")
	}
}

func TestSettings(t *testing.T) {
	for name, test := range map[string]struct {
		secret, runs string
		want         int
		problem      string
	}{
		"defaults":    {"x", "", 20, ""},
		"more runs":   {"x", "1000", 1000, ""},
		"no secret":   {"", "", 0, "RUNNER_SECRET"},
		"no number":   {"x", "many", 0, "API_RUNS_PER_VISITOR"},
		"no runs":     {"x", "0", 0, "API_RUNS_PER_VISITOR"},
		"minus a run": {"x", "-1", 0, "API_RUNS_PER_VISITOR"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Setenv("RUNNER_SECRET", test.secret)
			t.Setenv("API_RUNS_PER_VISITOR", test.runs)
			got, err := readSettings()
			if test.problem == "" && (err != nil || got.runsPerVisitor != test.want || got.behindProxy) {
				t.Errorf("readSettings() = %+v, %v", got, err)
			}
			if test.problem != "" && (err == nil || !strings.Contains(err.Error(), test.problem)) {
				t.Errorf("readSettings() = %v, want an error about %s", err, test.problem)
			}
		})
	}
}
