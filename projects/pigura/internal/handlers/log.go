package handlers

import (
	"log"
	"net/http"
	"time"
)

// logRequests returns a handler that passes each request on to next, and then logs the answer.
func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		answer := &statusWriter{w, http.StatusOK}
		next.ServeHTTP(answer, r)
		duration := time.Since(start).Round(time.Microsecond)
		log.Printf("%s %q %d %s", r.Method, r.URL.Path, answer.status, duration)
	})
}

// statusWriter is a ResponseWriter that remembers the status.
type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(status int) {
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}

// Unwrap is for http.ResponseController, which needs the original writer.
func (w *statusWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }
