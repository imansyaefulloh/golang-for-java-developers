---
title: "select and timeouts"
slug: select-and-timeouts
section: concurrency
summary: Take the taxi that answers first, and give up after half a second.
---

## The task

Call two taxi companies at the same time, and take the one that answers first. If nobody answers within 500 milliseconds, walk.

## How Go does it

Receiving from a channel waits for this one channel. `select` waits for several at once:

```go
select {
case a := <-first:
	…
case b := <-second:
	…
}
```

It looks like `switch`, but each case is a channel operation, either receiving or sending. `select` waits until one of them can go ahead, and runs that case only. If several are ready, it picks one at random.

Go has no `take` with a time limit, as Java's queues do. It doesn't need one, because time is a channel, too. `time.After` returns a channel that receives a value when the time is over. The timeout is then an ordinary case.

With `default`, `select` doesn't wait at all. It runs that case if no channel is ready:

```go
select {
case order := <-orders:
	fmt.Println(order)
default:
	fmt.Println("no orders yet")
}
```

Java solves this task with `invokeAny`, which also takes the first result and has a time limit. It works for tasks that return one value. `select` is more general, because it combines any channels, for example new work, a signal to stop, and a clock.

There is one more difference. `invokeAny` interrupts the slower call. In Go, nobody tells the other goroutine to stop. It sleeps until its time is over and then sends its answer. Lesson 25 shows how to stop it.

## Watch out for

- **The slower goroutine still needs a place for its answer.** Nobody receives it any more. Without the buffer of 1 in `call`, it would wait forever, and its memory would never be freed. This is called a goroutine leak.
- **`break` inside `select` leaves only the `select`,** as with `switch`. To leave a loop around it, use `return` or a label.
- **`time.After` in a loop starts again each time.** For a limit on the whole loop, create the channel once, before the loop.

## Try this

1. Raise the time limit to 850 milliseconds. Who comes in the third round?
2. Give both companies the same delay of 100 milliseconds, and run the program several times.
3. Add `default: fmt.Println("no answer yet")` to the `select`. Now nobody has time to answer.

Read more: [select in "A Tour of Go"](https://go.dev/tour/concurrency/5) and [timing out and moving on](https://go.dev/blog/concurrency-timeouts).
