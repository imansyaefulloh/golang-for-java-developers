// Package courier talks to the computer of the courier.
package courier

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"example.com/resi/parcel"
)

// Parcel is what the courier knows about a parcel.
type Parcel struct {
	Number string  `json:"number"`
	Status string  `json:"status"`
	Events []Event `json:"events"` // the oldest first
}

// Event is a step on the way of a parcel.
type Event struct {
	At     time.Time `json:"at"`
	Place  string    `json:"place"`
	Status string    `json:"status"`
}

// Client sends requests to the courier.
type Client struct {
	address, key string
	http         *http.Client
}

// New returns a client for the courier at an address, such as https://courier.example.
func New(address, key string, client *http.Client) *Client {
	return &Client{address: address, key: key, http: client}
}

// Track asks where a parcel is.
func (c *Client) Track(ctx context.Context, number string) (Parcel, error) {
	var p Parcel
	err := c.send(ctx, http.MethodGet, "/v1/parcels/"+url.PathEscape(number), nil, &p)
	return p, err
}

// Create announces a parcel, and returns the number that it gets.
// The number of the label doesn't matter.
func (c *Client) Create(ctx context.Context, l parcel.Label) (string, error) {
	type address struct {
		Name  string   `json:"name"`
		Lines []string `json:"lines"`
	}
	body := struct {
		From    address `json:"from"`
		To      address `json:"to"`
		Grams   int     `json:"grams"`
		Express bool    `json:"express"`
	}{address(l.From), address(l.To), l.Grams, l.Express}
	var created struct {
		Number string `json:"number"`
	}
	err := c.send(ctx, http.MethodPost, "/v1/parcels", body, &created)
	return created.Number, err
}

const (
	maxAttempts    = 3
	maxWait        = 30 * time.Second // before the next attempt
	attemptTimeout = 10 * time.Second
)

// send writes in as JSON, if there is any, and reads the answer into out.
// It tries again if the courier is busy or out of service, unless the courier
// wants us to wait for longer than maxWait.
func (c *Client) send(ctx context.Context, method, path string, in, out any) error {
	var body []byte
	if in != nil {
		var err error
		if body, err = json.Marshal(in); err != nil {
			return err
		}
	}
	for attempt := 1; ; attempt++ {
		wait, err := c.try(ctx, method, path, body, out)
		if attempt == maxAttempts || wait > maxWait || !mayRepeat(method, err) {
			return err
		}
		if wait == 0 {
			wait = time.Duration(attempt) * time.Second
		}
		if err := sleep(ctx, wait, err); err != nil {
			return err
		}
	}
}

// sleep waits before the next attempt. It returns an error if ctx ends, or if
// ctx would end before. Then the last error of the courier is the better answer.
func sleep(ctx context.Context, wait time.Duration, last error) error {
	if deadline, ok := ctx.Deadline(); ok && time.Until(deadline) <= wait {
		return last
	}
	select {
	case <-time.After(wait):
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// mayRepeat says whether a request can be sent again after an error. After
// ErrUnavailable, nobody knows whether a POST has created a parcel.
func mayRepeat(method string, err error) bool {
	return errors.Is(err, ErrBusy) || errors.Is(err, ErrUnavailable) && method == http.MethodGet
}

// try sends a request once. It also returns how long the courier wants us to wait, or 0.
func (c *Client) try(ctx context.Context, method, path string, body []byte, out any) (time.Duration, error) {
	ctx, cancel := context.WithTimeout(ctx, attemptTimeout)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, method, c.address+path, bytes.NewReader(body))
	if err != nil {
		return 0, err
	}
	request.Header.Set("Authorization", "Bearer "+c.key)
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	response, err := c.http.Do(request)
	if err != nil {
		return 0, err
	}
	defer response.Body.Close()
	if response.StatusCode/100 != 2 {
		seconds, err := strconv.Atoi(response.Header.Get("Retry-After"))
		if err != nil || seconds < 0 {
			seconds = 0
		}
		seconds = min(seconds, 1_000_000) // A Duration has room for no more than 292 years.
		return time.Duration(seconds) * time.Second, answerError(response)
	}
	if err := json.NewDecoder(response.Body).Decode(out); err != nil {
		return 0, fmt.Errorf("read the courier's answer: %w", err)
	}
	return 0, nil
}
