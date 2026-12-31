package main

import (
	"context"
	"fmt"
	"sync"
)

// userKey belongs to this package only.
type userKey struct{}

func withUser(name string) context.Context {
	ctx := context.Background()
	return context.WithValue(ctx, userKey{}, name)
}

func currentUser(ctx context.Context) string {
	name, ok := ctx.Value(userKey{}).(string)
	if !ok {
		return "nobody"
	}
	return name
}

func handle(ctx context.Context) string {
	return "hello, " + load(ctx)
}

// load is far away from the start of the request.
func load(ctx context.Context) string {
	return currentUser(ctx)
}

func main() {
	fmt.Println(handle(context.Background()))

	names := []string{"dewi", "budi"}
	answers := make([]string, len(names))
	var wg sync.WaitGroup
	for i, name := range names {
		wg.Go(func() {
			ctx := withUser(name)
			answers[i] = handle(ctx)
		})
	}
	wg.Wait()
	for _, answer := range answers {
		fmt.Println(answer)
	}

	// Work in another goroutine
	ctx := withUser("citra")
	done := make(chan string)
	go func() { done <- handle(ctx) }()
	fmt.Println("in the background:", <-done)
}
