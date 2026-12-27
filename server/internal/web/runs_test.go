package web

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/imansyaefulloh/golang-for-java-developers/server/internal/job"
	"github.com/imansyaefulloh/golang-for-java-developers/server/internal/limit"
	"github.com/imansyaefulloh/golang-for-java-developers/server/internal/queue"
)

// fakeQueue stands in for the real queue.
type fakeQueue struct {
	submit func(context.Context, job.Job, func(queue.Progress)) (job.Result, error)
	ready  int
}

func (f fakeQueue) Ready() int { return f.ready }
func (f fakeQueue) Submit(ctx context.Context, j job.Job, progress func(queue.Progress)) (job.Result, error) {
	return f.submit(ctx, j, progress)
}

func ends(result job.Result, err error) fakeQueue {
	return fakeQueue{submit: func(context.Context, job.Job, func(queue.Progress)) (job.Result, error) { return result, err }}
}

func handler(jobs Queue) http.Handler {
	return Handler(Config{Jobs: jobs, Visitors: limit.New(20, time.Minute, 2), Log: slog.New(slog.DiscardHandler)})
}

func post(t *testing.T, jobs Queue, body string) *httptest.ResponseRecorder {
	t.Helper()
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest("POST", "/api/runs", strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	handler(jobs).ServeHTTP(recorder, request)
	return recorder
}

const valid = `{"language":"go","files":[{"path":"main.go","content":"package main"}]}`

func TestRunStreamsWhatHappens(t *testing.T) {
	next := make(chan struct{})
	exit := 1
	jobs := fakeQueue{submit: func(_ context.Context, j job.Job, progress func(queue.Progress)) (job.Result, error) {
		if j.Language != job.Go || j.Files[0].Content != "package main" {
			t.Errorf("the queue got %+v", j)
		}
		progress(queue.Progress{Ahead: 2})
		<-next
		progress(queue.Progress{Running: true})
		<-next
		return job.Result{Status: job.RuntimeError, Stderr: "<b>oops</b>", ExitCode: &exit, DurationMs: 12}, nil
	}}
	server := httptest.NewServer(handler(jobs))
	defer server.Close()
	client := &http.Client{Timeout: 5 * time.Second}
	response, err := client.Post(server.URL+"/api/runs", "application/json", strings.NewReader(valid))
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if got := response.Header.Get("Content-Type"); got != "application/x-ndjson" {
		t.Errorf("content type = %q", got)
	}

	// Each line must arrive before the next thing happens.
	lines := bufio.NewReader(response.Body)
	for i, want := range []string{
		`{"event":"waiting","ahead":2}`,
		`{"event":"running"}`,
		`{"event":"result","status":"runtime_error","stdout":"","stderr":"<b>oops</b>","exitCode":1,"durationMs":12,"truncated":false}`,
	} {
		if i > 0 {
			next <- struct{}{}
		}
		if got, err := lines.ReadString('\n'); got != want+"\n" {
			t.Errorf("line %d = %q, %v, want %q", i, got, err, want)
		}
	}
	if rest, err := io.ReadAll(lines); len(rest) > 0 || err != nil {
		t.Errorf("after the result came %q, %v", rest, err)
	}
}

func TestStoppedProgramHasNoExitCode(t *testing.T) {
	body := post(t, ends(job.Result{Status: job.Timeout}, nil), valid).Body.String()
	if !strings.Contains(body, `"status":"timeout"`) || !strings.Contains(body, `"exitCode":null`) {
		t.Errorf("body = %s", body)
	}
}

func TestLostRunnerIsUnavailable(t *testing.T) {
	got := post(t, ends(job.Result{}, queue.ErrUnavailable), valid)
	if got.Code != http.StatusOK || got.Body.String() != "{\"event\":\"unavailable\"}\n" {
		t.Errorf("answer = %d %s", got.Code, got.Body)
	}
}

func TestProblems(t *testing.T) {
	neverRun := fakeQueue{submit: func(context.Context, job.Job, func(queue.Progress)) (job.Result, error) {
		panic("a refused job reached the queue")
	}}
	file := func(size int) string {
		body, _ := json.Marshal(job.Job{Language: job.Go, Files: []job.File{{Path: "main.go", Content: strings.Repeat("x", size)}}})
		return string(body)
	}
	tests := map[string]struct {
		jobs   Queue
		body   string
		status int
	}{
		"not JSON":             {neverRun, "package main", 400},
		"empty":                {neverRun, "", 400},
		"unknown field":        {neverRun, `{"language":"go","command":["sh"],"files":[]}`, 400},
		"something after it":   {neverRun, valid + valid, 400},
		"unknown language":     {neverRun, strings.Replace(valid, `"go"`, `"php"`, 1), 400},
		"unsafe path":          {neverRun, strings.Replace(valid, "main.go", "../main.go", 1), 400},
		"files too large":      {neverRun, file(job.MaxSource), 413},
		"body far too large":   {neverRun, file(maxBody), 413},
		"line full":            {ends(job.Result{}, queue.ErrFull), valid, 503},
		"something unexpected": {ends(job.Result{}, io.ErrUnexpectedEOF), valid, 500},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			got := post(t, test.jobs, test.body)
			if got.Code != test.status {
				t.Errorf("status = %d, want %d: %s", got.Code, test.status, got.Body)
			}
			if kind := got.Header().Get("Content-Type"); kind != "application/problem+json" {
				t.Errorf("content type = %q", kind)
			}
			var problem struct {
				Title  string
				Status int
			}
			if err := json.Unmarshal(got.Body.Bytes(), &problem); err != nil || problem.Status != test.status || problem.Title == "" {
				t.Errorf("problem = %s, %v", got.Body, err)
			}
		})
	}
}

func TestOnlyJSONIsAccepted(t *testing.T) {
	// A form on another site can send text/plain, but not application/json.
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest("POST", "/api/runs", strings.NewReader(valid))
	request.Header.Set("Content-Type", "text/plain")
	handler(ends(job.Result{}, nil)).ServeHTTP(recorder, request)
	if recorder.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", recorder.Code)
	}
}

func TestLeavingCancelsTheJob(t *testing.T) {
	canceled := make(chan struct{})
	jobs := fakeQueue{submit: func(ctx context.Context, _ job.Job, progress func(queue.Progress)) (job.Result, error) {
		progress(queue.Progress{Running: true})
		<-ctx.Done()
		close(canceled)
		return job.Result{}, ctx.Err()
	}}
	server := httptest.NewServer(handler(jobs))
	defer server.Close()
	response, err := http.Post(server.URL+"/api/runs", "application/json", strings.NewReader(valid))
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	select {
	case <-canceled:
	case <-time.After(5 * time.Second):
		t.Error("the job was not canceled")
	}
}

func TestHealth(t *testing.T) {
	recorder := httptest.NewRecorder()
	handler(fakeQueue{ready: 4}).ServeHTTP(recorder, httptest.NewRequest("GET", "/api/health", nil))
	if recorder.Code != 200 || strings.TrimSpace(recorder.Body.String()) != `{"status":"ok","runs":"on","readyRunners":4}` {
		t.Errorf("health = %d %s", recorder.Code, recorder.Body)
	}
}

func TestLogsHaveNoCodeAndNoAddress(t *testing.T) {
	var logs bytes.Buffer
	exit := 0
	jobs := ends(job.Result{Status: job.Success, Stdout: "secret-output", ExitCode: &exit}, nil)
	handler := Handler(Config{Jobs: jobs, Visitors: limit.New(20, time.Minute, 2), Log: slog.New(slog.NewTextHandler(&logs, nil))})
	for _, body := range []string{
		`{"language":"go","files":[{"path":"main.go","content":"secret-code"}]}`,
		`{"language":"go","files":[{"path":"secret-path","content":"secret-code"}]}`,
		`secret-code`,
	} {
		request := httptest.NewRequest("POST", "/api/runs?secret-query", strings.NewReader(body))
		request.Header.Set("Content-Type", "application/json")
		request.Header.Set("X-Forwarded-For", "198.51.100.7")
		request.Header.Set("User-Agent", "secret-agent")
		request.RemoteAddr = "203.0.113.9:4444"
		handler.ServeHTTP(httptest.NewRecorder(), request)
	}
	handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/secret-page", nil))
	if got := strings.Count(logs.String(), "status="); got != 4 {
		t.Errorf("%d requests were logged, want 4:\n%s", got, &logs)
	}
	for _, private := range []string{"secret", "198.51.100", "203.0.113"} {
		if strings.Contains(logs.String(), private) {
			t.Errorf("the log contains %q:\n%s", private, &logs)
		}
	}
}

func TestTooManyRuns(t *testing.T) {
	send := func(h http.Handler, body, from, header string) *httptest.ResponseRecorder {
		request := httptest.NewRequest("POST", "/api/runs", strings.NewReader(body))
		request.Header.Set("Content-Type", "application/json")
		request.Header.Set("X-Real-IP", header)
		request.RemoteAddr = from + ":4444"
		recorder := httptest.NewRecorder()
		h.ServeHTTP(recorder, request)
		return recorder
	}
	for name, test := range map[string]struct {
		proxy bool
		from  func(visitor string) (address, header string)
	}{
		"without a proxy": {false, func(visitor string) (string, string) { return visitor, "198.51.100.99" }},
		"behind a proxy":  {true, func(visitor string) (string, string) { return "172.18.0.2", visitor }},
	} {
		t.Run(name, func(t *testing.T) {
			h := Handler(Config{
				Jobs: ends(job.Result{Status: job.Success}, nil), Visitors: limit.New(2, time.Minute, 2),
				Log: slog.New(slog.DiscardHandler), BehindProxy: test.proxy,
			})
			address, header := test.from("203.0.113.7")
			for range 5 { // Refused for another reason, so they don't count.
				if got := send(h, "{}", address, header); got.Code != http.StatusBadRequest {
					t.Fatalf("status = %d", got.Code)
				}
			}
			for i, want := range []int{200, 200, 429} {
				got := send(h, valid, address, header)
				if got.Code != want {
					t.Errorf("run %d: status = %d, want %d", i+1, got.Code, want)
				}
				if want == 429 && (got.Header().Get("Retry-After") != "60" || got.Header().Get("Content-Type") != "application/problem+json") {
					t.Errorf("headers = %v", got.Header())
				}
			}
			address, header = test.from("203.0.113.8")
			if got := send(h, valid, address, header); got.Code != 200 {
				t.Errorf("another visitor: status = %d", got.Code)
			}
		})
	}
}

func TestRunsSwitchedOff(t *testing.T) {
	h := Handler(Config{
		Jobs: fakeQueue{submit: func(context.Context, job.Job, func(queue.Progress)) (job.Result, error) {
			panic("a job reached the queue although runs are off")
		}},
		Visitors: limit.New(20, time.Minute, 2), Log: slog.New(slog.DiscardHandler), RunsOff: true,
	})
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest("POST", "/api/runs", strings.NewReader(valid))
	request.Header.Set("Content-Type", "application/json")
	h.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusServiceUnavailable || recorder.Header().Get("Content-Type") != "application/problem+json" ||
		!strings.Contains(recorder.Body.String(), "switched off") {
		t.Errorf("run = %d %s", recorder.Code, recorder.Body)
	}
	recorder = httptest.NewRecorder()
	h.ServeHTTP(recorder, httptest.NewRequest("GET", "/api/health", nil))
	if recorder.Code != 200 || strings.TrimSpace(recorder.Body.String()) != `{"status":"ok","runs":"off","readyRunners":0}` {
		t.Errorf("health = %d %s", recorder.Code, recorder.Body)
	}
}
