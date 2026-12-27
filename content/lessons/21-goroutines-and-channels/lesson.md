---
title: "Goroutines and channels: a first look"
slug: goroutines-and-channels
section: concurrency
summary: Start slow tasks at the same time, and collect their answers.
output: varies   # Answers come in the order in which they are ready.
---

## The task

Ask three slow weather stations at the same time, and print each answer as soon as it arrives. One after the other, they would take 900 milliseconds.

## How Go does it

`go` in front of a call starts it in a **goroutine** and continues at once:

```go
go ask(s, answers)
```

Goroutines are very light, and the Go runtime spreads them over a few real threads. Java's closest match is the virtual thread, which this lesson's Java program uses. The difference is in how you use them: `go` gives you nothing back, neither a `Future` nor a thread to wait for. Any result of the function is lost.

Instead, goroutines pass values through a **channel**:

```go
answers := make(chan string)
answers <- "hello"   // send
text := <-answers    // receive
```

The arrow shows the direction in which the value moves. A channel has a type, here `string`, and is part of the language. In Java, a `BlockingQueue` comes closest.

There is one important difference. A channel created like this has no room to store anything. Sending waits until someone receives, and receiving waits until someone sends. A channel therefore passes on values *and* makes goroutines wait for each other.

In `ask`, the parameter type `chan<- string` allows only sending. The compiler refuses an accidental receive.

`main` receives exactly as many answers as there are stations. The fastest station comes first, whatever the order in the list.

This saves time because the program mostly *waits*. The sandbox has a single CPU, so three heavy calculations wouldn't finish sooner this way.

## Watch out for

- **When `main` ends, everything ends.** Goroutines that are still working are stopped without a message. In the Java program, closing `tasks` waits for the rest. Go has no such step here, so receiving the answers does that job.
- **A channel can block forever.** If nobody will ever send, the receiver waits. If all goroutines are stuck, Go ends the program with "all goroutines are asleep - deadlock!".
- **`go` needs a call.** Write `go ask(s, answers)`, with the arguments, and not `go ask`.

## Try this

1. Remove the loop that receives the answers. The program ends at once and prints no weather.
2. Undo that, and add another `<-answers` after the loop. No fourth answer comes, so Go reports a deadlock.
3. Undo that, and remove the word `go`. Now `main` itself wants to send, but nobody is receiving yet.

Read more: [goroutines in "A Tour of Go"](https://go.dev/tour/concurrency/1) and [concurrency in "Effective Go"](https://go.dev/doc/effective_go#concurrency).
