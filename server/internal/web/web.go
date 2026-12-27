// Package web answers visitors' requests to the api.
package web

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"github.com/imansyaefulloh/golang-for-java-developers/server/internal/job"
	"github.com/imansyaefulloh/golang-for-java-developers/server/internal/limit"
	"github.com/imansyaefulloh/golang-for-java-developers/server/internal/queue"
)

// Queue is where jobs wait for a runner.
type Queue interface {
	Submit(ctx context.Context, j job.Job, progress func(queue.Progress)) (job.Result, error)
	Ready() int
}

type health struct {
	Status       string `json:"status"`
	Runs         string `json:"runs"` // "on" or "off"
	ReadyRunners int    `json:"readyRunners"`
}

// Config is what the handler needs.
type Config struct {
	Jobs     Queue
	Visitors *limit.Visitors
	Log      *slog.Logger
	// BehindProxy means that nginx passes on the visitor's address. Without
	// nginx in front, visitors could claim any address.
	BehindProxy bool
	// RunsOff refuses all programs. Everything else keeps working.
	RunsOff bool
}

// Handler answers everything under /api.
func Handler(config Config) http.Handler {
	jobs, log := config.Jobs, config.Log
	mux := http.NewServeMux()
	mux.Handle("POST /api/runs", runs{config})
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		runs := "on"
		if config.RunsOff {
			runs = "off"
		}
		_ = json.NewEncoder(w).Encode(health{"ok", runs, jobs.Ready()})
	})
	return logged(mux, log)
}

// logged writes one line for each request. It names the route instead of the
// address or path, so nothing that identifies a visitor gets into the log.
func logged(next *http.ServeMux, log *slog.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		answer := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		_, route := next.Handler(r)
		next.ServeHTTP(answer, r)
		log.Info("request", "route", route, "status", answer.status, "ms", time.Since(start).Milliseconds())
	})
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (s *statusRecorder) WriteHeader(status int) {
	s.status = status
	s.ResponseWriter.WriteHeader(status)
}

// Unwrap lets http.ResponseController reach the real writer.
func (s *statusRecorder) Unwrap() http.ResponseWriter { return s.ResponseWriter }

// problem answers with an error in the format of RFC 9457.
func problem(w http.ResponseWriter, status int, title string) {
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{"title": title, "status": status})
}
