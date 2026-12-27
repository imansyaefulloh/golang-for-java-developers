package queue

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/imansyaefulloh/golang-for-java-developers/server/internal/job"
)

const secret = "runner-secret"

var program = job.Job{Language: job.Go, Files: []job.File{{Path: "main.go", Content: "package main"}}}

// start returns a queue with short waits, and a client for its runners.
func start(t *testing.T) (*Queue, *Client) {
	t.Helper()
	t.Parallel()
	q := New(secret)
	q.claimWait, q.lineWait, q.silence = 5*time.Second, 5*time.Second, 200*time.Millisecond
	server := httptest.NewServer(q.Runners())
	t.Cleanup(server.CloseClientConnections)
	return q, &Client{URL: server.URL, Secret: secret}
}

type outcome struct {
	result job.Result
	err    error
}

// submit adds a job in the background.
func submit(ctx context.Context, q *Queue, progress func(Progress)) <-chan outcome {
	done := make(chan outcome, 1)
	go func() {
		result, err := q.Submit(ctx, program, progress)
		done <- outcome{result, err}
	}()
	return done
}

func ignore(Progress) {}

func receive[T any](t *testing.T, from <-chan T, what string) T {
	t.Helper()
	select {
	case value := <-from:
		return value
	case <-time.After(5 * time.Second):
		t.Fatalf("waited too long for %s", what)
		panic("unreachable")
	}
}

func eventually(t *testing.T, what string, condition func() bool) {
	t.Helper()
	for end := time.Now().Add(5 * time.Second); time.Now().Before(end); time.Sleep(time.Millisecond) {
		if condition() {
			return
		}
	}
	t.Fatalf("waited too long until %s", what)
}

func (q *Queue) counts() (waiting int, running bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	return len(q.waiting), q.running != nil
}

func claim(t *testing.T, c *Client, runner string) *Claim {
	t.Helper()
	got, err := c.Claim(t.Context(), runner)
	if err != nil || got == nil {
		t.Fatalf("Claim() = %v, %v, want a job", got, err)
	}
	return got
}

func TestResultReachesTheVisitor(t *testing.T) {
	q, client := start(t)
	var mu sync.Mutex
	var seen []Progress
	done := submit(t.Context(), q, func(p Progress) { mu.Lock(); seen = append(seen, p); mu.Unlock() })

	got := claim(t, client, "one")
	if got.Job.Files[0].Content != program.Files[0].Content {
		t.Errorf("the runner got %+v, want %+v", got.Job, program)
	}
	report := client.Report(t.Context(), got)
	_ = report.Alive()
	exit := 0
	_ = report.Finish(job.Result{Status: job.Success, Stdout: "hi\n", ExitCode: &exit})

	end := receive(t, done, "the result")
	if end.err != nil || end.result.Status != job.Success || end.result.Stdout != "hi\n" {
		t.Errorf("Submit() = %+v, %v", end.result, end.err)
	}
	mu.Lock()
	defer mu.Unlock()
	if want := []Progress{{Ahead: 0}, {Running: true}}; !slices.Equal(seen, want) {
		t.Errorf("progress = %+v, want %+v", seen, want)
	}
	eventually(t, "the queue is empty", func() bool { w, r := q.counts(); return w == 0 && !r })
}

func TestOneJobRunsAndTenWait(t *testing.T) {
	q, client := start(t)
	first := submit(t.Context(), q, ignore)
	report := client.Report(t.Context(), claim(t, client, "one"))
	keepAlive(t, report)

	ahead := make(chan int, 100)
	for i := range MaxWaiting {
		submit(t.Context(), q, func(p Progress) { ahead <- p.Ahead })
		if got := receive(t, ahead, "a place in line"); got != i+1 {
			t.Errorf("job %d has %d ahead, want %d", i, got, i+1)
		}
	}
	if _, err := q.Submit(t.Context(), program, ignore); !errors.Is(err, ErrFull) {
		t.Errorf("Submit() with a full line = %v, want ErrFull", err)
	}

	// A second runner has to wait until the first job ends.
	second := make(chan *Claim, 1)
	go func() { got, _ := client.Claim(t.Context(), "two"); second <- got }()
	eventually(t, "the second runner waits", func() bool { return q.Ready() == 1 })
	select {
	case <-second:
		t.Fatal("two jobs ran at the same time")
	case <-time.After(50 * time.Millisecond):
	}
	_ = report.Finish(job.Result{Status: job.Success})
	receive(t, first, "the first result")
	if receive(t, second, "the second job") == nil {
		t.Error("the second runner got no job")
	}
}

func keepAlive(t *testing.T, report *Report) {
	go func() {
		for t.Context().Err() == nil && report.Alive() == nil {
			time.Sleep(20 * time.Millisecond)
		}
	}()
}

func TestWaitingTooLongEndsAsUnavailable(t *testing.T) {
	q, _ := start(t)
	q.lineWait = 30 * time.Millisecond
	if _, err := q.Submit(t.Context(), program, ignore); !errors.Is(err, ErrUnavailable) {
		t.Errorf("Submit() without runners = %v, want ErrUnavailable", err)
	}
	if waiting, _ := q.counts(); waiting != 0 {
		t.Errorf("%d jobs still wait", waiting)
	}
}

func TestLeavingRemovesAWaitingJob(t *testing.T) {
	q, _ := start(t)
	ctx, leave := context.WithCancel(t.Context())
	done := submit(ctx, q, ignore)
	eventually(t, "the job waits", func() bool { w, _ := q.counts(); return w == 1 })
	leave()
	if end := receive(t, done, "the end"); !errors.Is(end.err, context.Canceled) {
		t.Errorf("Submit() = %v, want context.Canceled", end.err)
	}
	if waiting, _ := q.counts(); waiting != 0 {
		t.Errorf("%d jobs still wait", waiting)
	}
}

func TestLeavingStopsARunningJob(t *testing.T) {
	q, client := start(t)
	ctx, leave := context.WithCancel(t.Context())
	done := submit(ctx, q, ignore)
	report := client.Report(t.Context(), claim(t, client, "one"))
	keepAlive(t, report)
	eventually(t, "the job runs", func() bool { _, r := q.counts(); return r })
	leave()
	receive(t, done, "the end")
	receive(t, report.Gone(), "the runner to notice")
	eventually(t, "there is room for the next job", func() bool { _, r := q.counts(); return !r })
}

func TestSilentRunnerEndsTheJob(t *testing.T) {
	q, client := start(t)
	done := submit(t.Context(), q, ignore)
	report := client.Report(t.Context(), claim(t, client, "one"))
	_ = report.Alive() // and then nothing
	if end := receive(t, done, "the end"); !errors.Is(end.err, ErrUnavailable) {
		t.Errorf("Submit() = %v, want ErrUnavailable", end.err)
	}
}

func TestAnotherRunnerTakesAJobThatNeverStarted(t *testing.T) {
	q, client := start(t)
	done := submit(t.Context(), q, ignore)
	lost := claim(t, client, "one") // never reports

	report := client.Report(t.Context(), claim(t, client, "two"))
	_ = report.Finish(job.Result{Status: job.Success})
	if end := receive(t, done, "the result"); end.err != nil {
		t.Errorf("Submit() = %v, want no error", end.err)
	}
	late := client.Report(t.Context(), lost)
	receive(t, late.Gone(), "the first runner to be refused")
}

func TestJobThatNeverStartsTwiceIsUnavailable(t *testing.T) {
	q, client := start(t)
	done := submit(t.Context(), q, ignore)
	claim(t, client, "one")
	claim(t, client, "two")
	if end := receive(t, done, "the end"); !errors.Is(end.err, ErrUnavailable) {
		t.Errorf("Submit() = %v, want ErrUnavailable", end.err)
	}
}

func TestEndlessJobIsUnavailable(t *testing.T) {
	q, client := start(t)
	q.runLimit = 100 * time.Millisecond
	done := submit(t.Context(), q, ignore)
	keepAlive(t, client.Report(t.Context(), claim(t, client, "one")))
	if end := receive(t, done, "the end"); !errors.Is(end.err, ErrUnavailable) {
		t.Errorf("Submit() = %v, want ErrUnavailable", end.err)
	}
}

func TestRunnerGetsOneJob(t *testing.T) {
	q, client := start(t)
	submit(t.Context(), q, ignore)
	submit(t.Context(), q, ignore)
	_ = client.Report(t.Context(), claim(t, client, "one")).Finish(job.Result{Status: job.Success})
	if got, err := client.Claim(t.Context(), "one"); err == nil {
		t.Errorf("a second Claim() = %v, want an error", got)
	}
}

func TestClaimWithoutJobsAsksToTryAgain(t *testing.T) {
	q, client := start(t)
	q.claimWait = 20 * time.Millisecond
	if got, err := client.Claim(t.Context(), "one"); got != nil || err != nil {
		t.Errorf("Claim() = %v, %v, want nothing", got, err)
	}
	if q.Ready() != 0 {
		t.Errorf("Ready() = %d, want 0", q.Ready())
	}
}

func TestWrongSecretsAreRefused(t *testing.T) {
	q, client := start(t)
	for _, wrong := range []string{"", "wrong", secret + "x"} {
		bad := &Client{URL: client.URL, Secret: wrong}
		if _, err := bad.Claim(t.Context(), "one"); err == nil {
			t.Errorf("Claim() with secret %q was accepted", wrong)
		}
	}

	done := submit(t.Context(), q, ignore)
	got := claim(t, client, "one")
	forged := client.Report(t.Context(), &Claim{ID: got.ID, Token: secret})
	_ = forged.Finish(job.Result{Status: job.Success, Stdout: "forged"})
	receive(t, forged.Gone(), "the forged report to be refused")
	_ = client.Report(t.Context(), got).Finish(job.Result{Status: job.Success, Stdout: "real"})
	if end := receive(t, done, "the result"); end.result.Stdout != "real" {
		t.Errorf("the visitor got %q, want the real result", end.result.Stdout)
	}
}

func TestQueueWithoutSecretRefusesEveryone(t *testing.T) {
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest("POST", "/claim", nil)
	request.Header.Set("Authorization", "Bearer ")
	New("").Runners().ServeHTTP(recorder, request)
	if recorder.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want 401", recorder.Code)
	}
}
