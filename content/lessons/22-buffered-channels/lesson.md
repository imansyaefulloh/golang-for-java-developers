---
title: "Buffered channels, closing and range"
slug: buffered-channels
section: concurrency
summary: Pass loaves of bread over a shelf with two places, until the baker stops.
---

## The task

A baker puts five loaves on a shelf that has room for two. A seller takes them, and stops when the baker is finished.

## How Go does it

In lesson 21, a channel had no room, so each send waited for a receiver. A **buffered** channel stores some values:

```go
shelf := make(chan string, 2)
```

Sending now waits only if the shelf is full, and receiving only if it is empty. `cap` tells how much fits, and `len` how much is there now. This is Java's `ArrayBlockingQueue`.

The baker says that no more will come by *closing* the channel:

```go
close(shelf)
```

`range` over a channel receives until the channel is closed **and** empty. Values that are still on the shelf are not lost.

Java's queues can't be closed. The usual replacement is a special last value, here `END`, which the receiver has to know.

If you receive without `range`, a second result tells whether the value is real:

```go
loaf, ok := <-shelf
```

After closing, `ok` is `false` and `loaf` is the zero value. Receiving from a closed channel never waits.

Closing is only a message to the receivers. Unlike a file, a channel doesn't have to be closed. You need it only if someone waits for the end, for example with `range`.

How large should a buffer be? Start without one. A small buffer helps if one side works in bursts. A large one often only hides for a while that the receiver is too slow.

## Watch out for

- **Only the sender closes a channel.** Sending on a closed channel stops the program, and the receiver can't know whether more is coming. With several senders, close it only after all of them have finished.
- **Closing twice also stops the program.** That's why `defer close(…)` at the beginning of the one sender is a good habit.
- **A forgotten `close` blocks the receiver forever.** `range` keeps waiting. Go reports a deadlock only if no other goroutine can continue either.

## Try this

1. Remove the line with `defer close(shelf)`. All loaves are sold, and then?
2. Undo that, and remove only the word `defer`. The baker now closes the shelf first, and then tries to use it.
3. After the loop, add `loaf, ok := <-shelf` and print both with `%q` and `%v`.

Read more: [range and close in "A Tour of Go"](https://go.dev/tour/concurrency/4) and [channels in "Effective Go"](https://go.dev/doc/effective_go#channels).
