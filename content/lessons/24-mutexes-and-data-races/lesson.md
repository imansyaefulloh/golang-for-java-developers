---
title: "Mutexes and data races"
slug: mutexes-and-data-races
section: concurrency
summary: Count visitors at four doors without losing any of them.
---

## The task

A museum has four doors, and 1,000 visitors come through each. All doors use the same counter. Print the total.

## How Go does it

Goroutines share memory, like threads in Java. If two of them use the same variable at the same time and at least one changes it, that is a **data race**. Both may read the same number and add one to it, and a visitor is lost.

A `sync.Mutex` lets only one goroutine continue at a time:

```go
c.mu.Lock()
defer c.mu.Unlock()
```

In Java, every object can be a lock, and `synchronized` uses it. In Go, the lock is a field that you add and name yourself, usually `mu`. It stands above the fields that it protects. `defer` unlocks it, however the method ends. The closest match in Java is a `ReentrantLock`.

The zero value of a `Mutex` is unlocked and ready, so `Counter` needs no constructor.

A `sync.WaitGroup` waits for goroutines. `doors.Go` starts a function in a new goroutine, and `doors.Wait` waits until all of them have ended. In older code, you will see `Add(1)` and `Done()` instead.

Go's standard library also has `sync.RWMutex` for many readers and few writers, and `sync/atomic` for single numbers, like `AtomicInteger`.

When do you use a channel, and when a mutex? A common answer: channels pass data and work from one goroutine to another, and a mutex protects a value that several of them share. A counter is a clear case for a mutex.

On your own computer, `go run -race .` finds data races while the program runs. It names both places in the code. Java has nothing like this built in.

## Watch out for

- **A Go mutex can't be locked twice.** If `Add` called `Total`, it would wait for itself forever. Java's `synchronized` allows this.
- **Never copy a struct that contains a mutex.** The copy has its own lock. Use pointer receivers, and pass pointers.
- **Reading needs the lock, too.** Without it, `Total` could return an old value.
- **Maps aren't safe either.** If goroutines write to a map at the same time, Go often notices and stops the whole program.

## Try this

1. Remove the two lines with `mu` from `Add`. How many visitors are left?
2. Leave them out, and also remove the line with `runtime.Gosched()` and the import of `runtime`. The result may be right now, although the race is still there. That's what makes races hard to find.
3. Undo both, and call `c.Total()` at the end of `Add`.

Read more: [the `sync` package](https://pkg.go.dev/sync) and [the data race detector](https://go.dev/doc/articles/race_detector).
