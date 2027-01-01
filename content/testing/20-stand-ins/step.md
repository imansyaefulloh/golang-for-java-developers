---
title: Stubs, mocks and fakes without a library
slug: stand-ins
section: stand-ins
summary: Replace what your code depends on with a few lines of Go.
mode: test
---

## What you build

A package that tells customers where their parcels are. It needs somebody who knows that, and somebody who sends messages. In a test, both are played by stand-ins.

## Build it

```go file=notice/notice.go
```

`Tracker` and `Sender` are interfaces **in the package that uses them**, with only the methods that it needs. `*courier.Client` fits `Tracker` without knowing it, as you saw in [lesson 12](/lessons/interfaces). That is the whole dependency injection: a parameter.

```go file=notice/notice_test.go
```

People use many names for stand-ins, and not always the same way. These are common:

- **A stub** gives prepared answers. Here, this is `stubTracker`.
- **A spy** also remembers what happened, as `outbox` does.
- **A mock** knows which calls must come, and fails for others. We don't use one.
- **A fake** really works, but in a simpler way. You write one in the next chapter.

### And Mockito?

With Mockito, the stub and the check look like this:

```java java=NoticeTest.java region=mocks
```

Go has libraries for this, too. [gomock](https://github.com/uber-go/mock) generates mocks from interfaces, and Testify has a package `mock`. They can save work with large interfaces. With small ones, as they are usual in Go, a struct with one method is shorter, and everybody can read it.

There is a second reason. A mock checks **which calls** your code makes. If you later ask the courier for two parcels at once, such a test fails, although customers get the same messages. Our tests look at the outbox. That is a result that matters.

## Try it

1. Run both programs here. In Go, let `Tell` ignore the error of `Status`, and see what the second test says.
2. In your project, move the line `s.told[number] = p.Status` in front of `Send`. Only `TestUpdateTriesFailedMessageAgain` fails. Without it, customers would never hear about a message that got lost. Undo it.
3. Add a method `Cancel` to `Tracker`. Now each stand-in needs it. Large interfaces make tests expensive. Undo it.

Read more: [Mocks aren't stubs, by Martin Fowler](https://martinfowler.com/articles/mocksArentStubs.html).
