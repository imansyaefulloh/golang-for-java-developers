package handlers

import (
	"context"
	"log"
	"runtime/debug"
	"sync"
	"sync/atomic"
	"time"
)

// maxJobs is how many jobs can run at the same time.
const maxJobs = 100

// Jobs is work that nobody waits for in the browser.
type Jobs struct {
	running sync.WaitGroup
	count   atomic.Int64
}

// Go starts a job in the background, and logs what goes wrong. It drops the job if too many are running.
func (j *Jobs) Go(job func(ctx context.Context) error) {
	if j.count.Add(1) > maxJobs {
		j.count.Add(-1)
		log.Print("too many jobs, so a new one was dropped")
		return
	}
	j.running.Go(func() {
		defer j.count.Add(-1)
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
