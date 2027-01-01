---
title: Late parcels at any time of day
slug: late-parcels
section: courier-and-clock
summary: Test a rule about days, just before and just after midnight.
---

## What you build

The page with late parcels has a simple rule. A normal parcel arrives on the third day after it was sent, and an express parcel on the next day. After that, it is late.

Nobody has tested this rule, because it reads the real clock. And the people in the shop say: "Sometimes the list is wrong in the morning."

## Build it

You know the way from chapter 25: the time becomes a parameter. Then a test can stand at any moment, and the best moments are around midnight:

```go file=shop/late_test.go
```

If you first move the old calculation into `late`, five cases of the table fail. Here is one of them:

```
--- FAIL: TestLate/start_of_the_fourth_day
    late at 2027-01-08 00:00:00 +0700 WIB is false, want true
```

**The fifth bug.** The old code cut off the hours with `Truncate(24 * time.Hour)`. But `Truncate` knows nothing about places, and always cuts at midnight in UTC. In Bandung, that is seven in the morning. So until seven, the list was still the one of yesterday.

```go file=shop/late.go
```

- **`time.Date`** accepts the day 35, and makes the right day of the next month from it. So you add days, and not 24 hours.
- **The zone** is the one of the shop, wherever the server is.

A fixed zone is enough here, because Indonesia has no summer time. For Berlin, you would use `time.LoadLocation`.

### The clock of the app

```go file=shop/app.go change
```

```go file=shop/handlers.go change
```

```go file=shop/main.go change
```

The pages had the same mistake in a small form. They showed times in the zone of the server:

```go file=shop/pages.go change
```

```html file=shop/pages/home.html change
```

```html file=shop/pages/parcel.html change
```

Now the tests have a clock that stands still, and don't need `TestMain` any more:

```go file=shop/start_test.go change
```

```go file=shop/today_test.go change
```

```go file=shop/pages_test.go change
```

```text file=shop/testdata/today.txt change
```

The golden file now has real dates instead of `SOME DAY`, and the events have the time of Bandung.

In Java, `java.time` makes this mistake harder, because a `LocalDate` needs a zone. The clock is a bean, and a test replaces it:

```java java=ShopControllerTest.java region=late
```

## Try it

1. Run the tests as if your computer were somewhere else: `TZ=America/New_York go test -count=1 ./shop`.
2. In `late`, write `now.After(end)` instead of `!now.Before(end)`. Only the cases at exactly 0:00 fail. Undo it.

Read more: [`time.Time.Truncate`](https://pkg.go.dev/time#Time.Truncate) and [`time.Date`](https://pkg.go.dev/time#Date).

## Bug hunt

`Next` says when the courier comes to the shop next. It comes from Monday to Saturday at 16:00 in Bandung. Who is ready at exactly 16:00 is too late for this day.

`now` can be in any time zone, and so can the result.

The code is in `hunts/17-courier-and-clock`, with four bugs. In `projects/resi-workshop`, run:

```bash
go run ./hunt 17
```

```go solution=17-courier-and-clock/pickup_test.go
```
