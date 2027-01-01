---
title: One test through everything
slug: whole-story
section: whole-app
summary: Start the whole program, and use it once as a person does.
---

## What you build

Each part has its tests now. But does `main` connect them in the right way? In chapter 38, you could forget the printer, and no test noticed.

One test answers that. It starts the whole program, with a real database, real connections, and another process that prints. Only the courier is the fake from your own package.

## Build it

The program only takes the **address** of a courier. But `couriertest.NewClient` returns a client, and no address. So your package lacks something. Add it, and the old function gets shorter:

```go file=courier/couriertest/client.go change
```

That happens to every package: the second user has another need than the first one.

```go file=shop/story_test.go
```

- **`startShop`** is from chapter 39, and `testPrinter` from chapter 48. What you built for small tests carries the big one.
- **It tells one story,** in the order of a real day: send, print, deliver, look. It doesn't repeat the cases of the other tests, such as wrong forms.
- **It starts the program twice.** So it also proves that the parcels are in the database, and not only in memory.

It takes less than a tenth of a second here. If such a test fails, it tells you that something is wrong, but often not what. That is why it is only one.

`@SpringBootTest` starts the whole app in the same way, on a free port:

```java java=StoryTest.java region=story
```

### And the browser?

No test here clicks on a button. This app has no JavaScript, so a form is a request and nothing more. With JavaScript, you would use a tool that drives a browser, such as Playwright.

## Try it

1. Run only this test: `go test -v -run TestStory ./shop`.
2. In `main.go`, forget the line with `print:`. Now there is a test that notices it. Undo it.

Read more: [the practical test pyramid](https://martinfowler.com/articles/practical-test-pyramid.html).
