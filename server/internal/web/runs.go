package web

import (
	"encoding/json"
	"errors"
	"io"
	"math"
	"mime"
	"net"
	"net/http"
	"strconv"
	"time"

	"github.com/imansyaefulloh/golang-for-java-developers/server/internal/job"
	"github.com/imansyaefulloh/golang-for-java-developers/server/internal/queue"
)

const (
	// maxBody leaves room for JSON, which can make 64 KB of code up to six
	// times larger.
	maxBody = 6*job.MaxSource + 4<<10
	// bodyWait is how long a visitor may take to send a job.
	bodyWait = 10 * time.Second
)

var errNotJSON = errors.New("send one job as application/json")

// These are the lines of the answer, one JSON object each.
type (
	waitingLine struct {
		Event string `json:"event"`
		Ahead int    `json:"ahead"`
	}
	plainLine struct {
		Event string `json:"event"`
	}
	resultLine struct {
		Event string `json:"event"`
		job.Result
	}
)

type runs struct{ Config }

func (s runs) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if s.RunsOff {
		problem(w, http.StatusServiceUnavailable, "running programs is switched off")
		return
	}
	j, err := readJob(w, r)
	if err != nil {
		if tooLarge := new(http.MaxBytesError); errors.As(err, &tooLarge) || errors.Is(err, job.ErrTooLarge) {
			problem(w, http.StatusRequestEntityTooLarge, job.ErrTooLarge.Error())
			return
		}
		problem(w, http.StatusBadRequest, err.Error())
		return
	}

	done, wait, ok := s.Visitors.Start(s.address(r))
	if !ok {
		w.Header().Set("Retry-After", strconv.Itoa(int(math.Ceil(wait.Seconds()))))
		problem(w, http.StatusTooManyRequests, "you are running too many programs")
		return
	}
	defer done()

	out := &stream{w: w}
	result, err := s.Jobs.Submit(r.Context(), j, func(p queue.Progress) {
		if p.Running {
			out.send(plainLine{"running"})
		} else {
			out.send(waitingLine{"waiting", p.Ahead})
		}
	})
	switch {
	case err == nil:
		out.send(resultLine{"result", result})
	case r.Context().Err() != nil: // The visitor left.
	case errors.Is(err, queue.ErrUnavailable):
		out.send(plainLine{"unavailable"})
	case errors.Is(err, queue.ErrFull):
		problem(w, http.StatusServiceUnavailable, err.Error())
	case out.started:
		s.Log.Error("run failed", "error", err)
		out.send(plainLine{"unavailable"})
	default:
		s.Log.Error("run failed", "error", err)
		problem(w, http.StatusInternalServerError, "something went wrong")
	}
}

// address returns where a request came from.
func (s runs) address(r *http.Request) string {
	if s.BehindProxy {
		return r.Header.Get("X-Real-IP")
	}
	host, _, _ := net.SplitHostPort(r.RemoteAddr)
	return host
}

// readJob reads and checks the one job in a request.
func readJob(w http.ResponseWriter, r *http.Request) (job.Job, error) {
	var j job.Job
	if kind, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || kind != "application/json" {
		return j, errNotJSON
	}
	// Only for the body. A deadline that stays would end long runs.
	control := http.NewResponseController(w)
	_ = control.SetReadDeadline(time.Now().Add(bodyWait))
	defer func() { _ = control.SetReadDeadline(time.Time{}) }()

	in := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBody))
	in.DisallowUnknownFields()
	if err := in.Decode(&j); err != nil {
		if tooLarge := new(http.MaxBytesError); errors.As(err, &tooLarge) {
			return j, err
		}
		return j, errNotJSON
	}
	if _, err := in.Token(); !errors.Is(err, io.EOF) {
		return j, errNotJSON
	}
	return j, j.Check()
}

// stream sends lines that arrive at once. The first one also sends the headers,
// so before that, a problem can still be reported with its own status.
type stream struct {
	w       http.ResponseWriter
	started bool
}

func (s *stream) send(line any) {
	if !s.started {
		s.started = true
		s.w.Header().Set("Content-Type", "application/x-ndjson")
		s.w.Header().Set("Cache-Control", "no-store")
		s.w.Header().Set("X-Accel-Buffering", "no") // nginx must not hold lines back
	}
	// If this fails, the visitor left, and the request's context ends the job.
	lines := json.NewEncoder(s.w)
	lines.SetEscapeHTML(false)
	_ = lines.Encode(line)
	_ = http.NewResponseController(s.w).Flush()
}
