package queue

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sync"

	"github.com/imansyaefulloh/golang-for-java-developers/server/internal/job"
)

// ErrRefused means that the api doesn't want this runner. Asking again is useless.
var ErrRefused = errors.New("the api refused this runner")

// Client is how a runner talks to the queue.
type Client struct {
	URL    string
	Secret string
}

func (c *Client) post(ctx context.Context, path, secret, runner string, body io.Reader) (*http.Response, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, c.URL+path, body)
	if err != nil {
		return nil, err
	}
	request.Header.Set("Authorization", "Bearer "+secret)
	if runner != "" {
		request.Header.Set("Runner", runner)
	}
	return http.DefaultClient.Do(request)
}

// Claim waits for a job. It returns nil without an error when there was none,
// and the runner should ask again.
func (c *Client) Claim(ctx context.Context, runner string) (*Claim, error) {
	response, err := c.post(ctx, "/claim", c.Secret, runner, nil)
	if err != nil {
		return nil, fmt.Errorf("ask for a job: %w", err)
	}
	defer response.Body.Close()
	switch response.StatusCode {
	case http.StatusOK:
		var claim Claim
		if err := json.NewDecoder(response.Body).Decode(&claim); err != nil {
			return nil, fmt.Errorf("read the job: %w", err)
		}
		return &claim, nil
	case http.StatusNoContent:
		return nil, nil
	case http.StatusUnauthorized, http.StatusConflict:
		return nil, fmt.Errorf("%w: %s", ErrRefused, response.Status)
	default:
		return nil, fmt.Errorf("ask for a job: %s", response.Status)
	}
}

// Report is an open connection about one job.
type Report struct {
	mu   sync.Mutex
	body *io.PipeWriter
	gone chan struct{}
}

// Report starts reporting on a job.
func (c *Client) Report(ctx context.Context, claim *Claim) *Report {
	read, write := io.Pipe()
	r := &Report{body: write, gone: make(chan struct{})}
	go func() {
		defer close(r.gone)
		response, err := c.post(ctx, "/jobs/"+claim.ID+"/report", claim.Token, "", read)
		if err == nil {
			response.Body.Close()
			err = io.ErrClosedPipe
		}
		read.CloseWithError(err)
	}()
	return r
}

func (r *Report) send(line message) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	return json.NewEncoder(r.body).Encode(line)
}

// Alive says that the job is still running. The queue gives up on a runner that
// is silent for too long.
func (r *Report) Alive() error { return r.send(message{}) }

// Finish sends the result and waits until it has arrived.
func (r *Report) Finish(result job.Result) error {
	err := r.send(message{Result: &result})
	r.Close()
	return err
}

// Close ends the report. Without a result, the queue counts the job as lost.
func (r *Report) Close() {
	r.body.Close()
	<-r.gone
}

// Gone is closed when nobody listens anymore, so the job should stop.
func (r *Report) Gone() <-chan struct{} { return r.gone }
