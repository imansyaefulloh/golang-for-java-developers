package queue

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/imansyaefulloh/golang-for-java-developers/server/internal/job"
)

// maxReport is the most a runner may send about one job. JSON can make 64 KB of
// output several times larger.
const maxReport = 2 << 20

// Claim is a job for one runner, with the token to report on it.
type Claim struct {
	ID    string  `json:"id"`
	Token string  `json:"token"`
	Job   job.Job `json:"job"`
}

// message is one line of a report. Without a result, it only means that the
// runner is still there.
type message struct {
	Result *job.Result `json:"result,omitempty"`
}

// Runners answers runners. Only the internal network may reach it.
func (q *Queue) Runners() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /claim", q.claim)
	mux.HandleFunc("POST /jobs/{id}/report", q.report)
	return mux
}

func hasSecret(r *http.Request, want string) bool {
	got, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	return ok && want != "" && subtle.ConstantTimeCompare([]byte(got), []byte(want)) == 1
}

func (q *Queue) claim(w http.ResponseWriter, r *http.Request) {
	if !hasSecret(r, q.secret) {
		http.Error(w, "unknown runner", http.StatusUnauthorized)
		return
	}
	if !q.firstTime(r.Header.Get("Runner")) {
		http.Error(w, "a runner gets one job", http.StatusConflict)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), q.claimWait)
	defer cancel()
	claim := q.next(ctx)
	if claim == nil {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	q.mu.Lock()
	if len(q.served) > 10_000 {
		clear(q.served) // Runners from long ago don't come back.
	}
	q.served[r.Header.Get("Runner")] = true
	q.mu.Unlock()
	_ = json.NewEncoder(w).Encode(claim)
}

// firstTime says whether a runner has a name and had no job yet.
func (q *Queue) firstTime(runner string) bool {
	q.mu.Lock()
	defer q.mu.Unlock()
	return runner != "" && !q.served[runner]
}

// report reads what a runner says about its job until the result arrives.
// Ending the response early tells the runner to stop.
func (q *Queue) report(w http.ResponseWriter, r *http.Request) {
	control := http.NewResponseController(w)
	// The server normally reads the rest of a request before it answers. These
	// three let the answer through at once, so the runner knows it should stop.
	_ = control.EnableFullDuplex()
	w.Header().Set("Connection", "close")
	defer func() { _ = control.SetReadDeadline(time.Now()) }()

	t := q.startReport(r)
	if t == nil {
		http.Error(w, "not your job", http.StatusUnauthorized)
		return
	}
	lines := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxReport))
	for {
		var line message
		// A container that is killed may leave its connection open.
		if control.SetReadDeadline(time.Now().Add(q.silence)) != nil || lines.Decode(&line) != nil {
			t.finish(job.Result{}, ErrUnavailable)
			return
		}
		if line.Result != nil {
			t.finish(*line.Result, nil)
			return
		}
		select {
		case <-t.done:
			return
		default:
		}
	}
}

// startReport returns the running job if the request has its token, and nobody
// reported on it before.
func (q *Queue) startReport(r *http.Request) *ticket {
	q.mu.Lock()
	defer q.mu.Unlock()
	t := q.running
	if t == nil || t.id != r.PathValue("id") || !hasSecret(r, t.token) || t.reporting {
		return nil
	}
	t.reporting = true
	q.announce()
	return t
}
