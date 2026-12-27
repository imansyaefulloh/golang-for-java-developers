// Package queue holds visitors' jobs and hands them to runners, one at a time.
// Runners are closed containers that ask for work. Nothing here runs a job.
package queue

import (
	"context"
	"crypto/rand"
	"errors"
	"slices"
	"sync"
	"time"

	"github.com/imansyaefulloh/golang-for-java-developers/server/internal/job"
)

// MaxWaiting is how many jobs can wait while another one runs.
const MaxWaiting = 10

var (
	// ErrFull means that the line is full.
	ErrFull = errors.New("too many jobs are waiting")
	// ErrUnavailable means that no runner took the job in time, or that its
	// runner disappeared.
	ErrUnavailable = errors.New("no runner could finish the job")
)

// Queue is safe for use by several goroutines.
type Queue struct {
	secret    string
	lineWait  time.Duration // how long a job may wait for a runner
	claimWait time.Duration // how long a runner waits before it asks again
	silence   time.Duration // how long a runner with a job may be quiet
	runLimit  time.Duration // how long it may take, also if it isn't quiet

	mu      sync.Mutex
	changed chan struct{} // closed and replaced when anything below changes
	waiting []*ticket
	running *ticket
	ready   int             // runners that wait for a job
	served  map[string]bool // runners that had their one job
}

// ticket is a job's place in the queue. The mutex of the queue protects token,
// reporting and retried. The outcome may be read once done is closed.
type ticket struct {
	id, token string
	job       job.Job
	reporting bool
	retried   bool

	once   sync.Once
	done   chan struct{}
	result job.Result
	err    error
}

func (t *ticket) finish(result job.Result, err error) {
	t.once.Do(func() {
		t.result, t.err = result, err
		close(t.done)
	})
}

// New returns a queue for runners that know the secret.
func New(secret string) *Queue {
	return &Queue{
		secret:    secret,
		lineWait:  20 * time.Second,
		claimWait: time.Minute,
		silence:   5 * time.Second,
		// The runner stops programs after 15 seconds. This is for a runner that doesn't.
		runLimit: 25 * time.Second,
		changed:  make(chan struct{}),
		served:   map[string]bool{},
	}
}

// Progress is news about a job that hasn't ended.
type Progress struct {
	Running bool
	Ahead   int // jobs that come first, while this one waits
}

// Submit adds a job and returns its result. It calls progress when the job's
// place in line changes and when it starts, but never before a refusal with
// ErrFull. Canceling the context withdraws the job, also while it runs.
func (q *Queue) Submit(ctx context.Context, j job.Job, progress func(Progress)) (job.Result, error) {
	t := &ticket{id: rand.Text(), token: rand.Text(), job: j, done: make(chan struct{})}
	q.mu.Lock()
	if len(q.waiting) >= MaxWaiting {
		q.mu.Unlock()
		return job.Result{}, ErrFull
	}
	q.waiting = append(q.waiting, t)
	q.announce()
	q.mu.Unlock()
	defer q.withdraw(t)

	deadline := time.Now().Add(q.lineWait)
	timeUp := time.After(q.lineWait)
	last := Progress{Ahead: -1}
	for {
		q.mu.Lock()
		changed, place := q.changed, slices.Index(q.waiting, t)
		now := last
		switch {
		case place >= 0:
			now.Ahead = place
			if q.running != nil {
				now.Ahead++
			}
		case t.reporting:
			now = Progress{Running: true}
		}
		q.mu.Unlock()

		if place >= 0 && !time.Now().Before(deadline) {
			return job.Result{}, ErrUnavailable
		}
		if now != last {
			progress(now)
			last = now
		}
		select {
		case <-t.done:
			return t.result, t.err
		case <-ctx.Done():
			return job.Result{}, ctx.Err()
		case <-changed:
		case <-timeUp:
		}
	}
}

// Ready counts the runners that wait for a job.
func (q *Queue) Ready() int {
	q.mu.Lock()
	defer q.mu.Unlock()
	return q.ready
}

// announce wakes everyone who waits for a change. The caller holds the mutex.
func (q *Queue) announce() {
	close(q.changed)
	q.changed = make(chan struct{})
}

// withdraw forgets a job. If it runs, its runner is told to stop.
func (q *Queue) withdraw(t *ticket) {
	q.mu.Lock()
	if place := slices.Index(q.waiting, t); place >= 0 {
		q.waiting = slices.Delete(q.waiting, place, place+1)
		q.announce()
	}
	q.mu.Unlock()
	t.finish(job.Result{}, context.Canceled)
}

// next waits until it is a runner's turn. It returns nil when the wait is over.
func (q *Queue) next(ctx context.Context) *Claim {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.ready++
	defer func() { q.ready-- }()
	for ctx.Err() == nil {
		if q.running == nil && len(q.waiting) > 0 {
			t := q.waiting[0]
			q.waiting, q.running = slices.Delete(q.waiting, 0, 1), t
			q.announce()
			go q.watch(t)
			return &Claim{ID: t.id, Token: t.token, Job: t.job}
		}
		changed := q.changed
		q.mu.Unlock()
		select {
		case <-changed:
		case <-ctx.Done():
		}
		q.mu.Lock()
	}
	return nil
}

// watch makes room for the next job when this one ends, also if its runner
// never starts or never stops.
func (q *Queue) watch(t *ticket) {
	select {
	case <-t.done:
	case <-time.After(q.silence):
		if q.retry(t) {
			return
		}
	}
	select {
	case <-t.done:
	case <-time.After(q.runLimit):
		t.finish(job.Result{}, ErrUnavailable)
	}
	q.mu.Lock()
	defer q.mu.Unlock()
	q.running = nil
	q.announce()
}

// retry puts a job back at the front if its runner took it but never started.
// That is safe once. The second time, the job ends.
func (q *Queue) retry(t *ticket) bool {
	q.mu.Lock()
	defer q.mu.Unlock()
	if t.reporting {
		return false
	}
	if t.retried {
		t.finish(job.Result{}, ErrUnavailable)
		return false
	}
	select {
	case <-t.done: // The visitor left just now.
		return false
	default:
	}
	t.retried, t.token = true, rand.Text()
	q.running, q.waiting = nil, slices.Insert(q.waiting, 0, t)
	q.announce()
	return true
}
