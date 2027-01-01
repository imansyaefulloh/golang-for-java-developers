package courier_test

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"testing/synctest"
	"time"

	"example.com/resi/courier"
)

// busy is a handler that wants every client to wait for 30 seconds.
func busy(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Retry-After", "30")
	w.WriteHeader(http.StatusTooManyRequests)
}

// silent is a handler that never answers. When the client has given up, it
// panics, because a normal return would send an empty answer.
func silent(w http.ResponseWriter, r *http.Request) {
	<-r.Context().Done()
	panic(http.ErrAbortHandler)
}

func TestTimeLimits(t *testing.T) {
	tests := []struct {
		name    string
		handler http.HandlerFunc
		context func(context.Context) (context.Context, context.CancelFunc)
		after   time.Duration
		want    error
	}{
		{"a silent courier", silent, context.WithCancel, 10 * time.Second, context.DeadlineExceeded},
		{"the caller has less time", silent, timeout(4 * time.Second), 4 * time.Second, context.DeadlineExceeded},
		{"the caller stops a request", silent, cancelAfter(3 * time.Second), 3 * time.Second, context.Canceled},
		{"the caller stops the waiting", busy, cancelAfter(3 * time.Second), 3 * time.Second, context.Canceled},
		{"waiting makes no sense", busy, timeout(20 * time.Second), 0, courier.ErrBusy},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				client := newClient(t, test.handler)
				ctx, cancel := test.context(t.Context())
				defer cancel()
				start := time.Now()
				_, err := client.Track(ctx, "RSI123456782")
				if !errors.Is(err, test.want) {
					t.Errorf("error %v, want %v", err, test.want)
				}
				if got := time.Since(start); got != test.after {
					t.Errorf("Track took %v, want %v", got, test.after)
				}
			})
		})
	}
}

func timeout(d time.Duration) func(context.Context) (context.Context, context.CancelFunc) {
	return func(ctx context.Context) (context.Context, context.CancelFunc) {
		return context.WithTimeout(ctx, d)
	}
}

func cancelAfter(d time.Duration) func(context.Context) (context.Context, context.CancelFunc) {
	return func(ctx context.Context) (context.Context, context.CancelFunc) {
		ctx, cancel := context.WithCancel(ctx)
		time.AfterFunc(d, cancel)
		return ctx, cancel
	}
}
