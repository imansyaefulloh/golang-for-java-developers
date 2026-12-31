package handlers

import (
	"context"
	"log"
	"runtime/debug"
	"sync"
	"time"
)

// Jobs is work that nobody waits for in the browser.
type Jobs struct{ running sync.WaitGroup }

// Go starts a job in the background, and logs what goes wrong.
func (j *Jobs) Go(job func(ctx context.Context) error) {
	j.running.Go(func() {
		defer func() {
			if problem := recover(); problem != nil {
				log.Printf("panic in a job: %v\n%s", problem, debug.Stack())
			}
		}()
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if err := job(ctx); err != nil {
			log.Print(err)
		}
	})
}

// Wait returns when all jobs are done.
func (j *Jobs) Wait() { j.running.Wait() }
