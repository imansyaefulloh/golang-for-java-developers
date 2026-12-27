package main

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// scan needs 200 milliseconds, but stops early if asked to.
func scan(ctx context.Context) error {
	select {
	case <-time.After(200 * time.Millisecond):
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// scanBook returns how many pages it finished.
func scanBook(ctx context.Context, pages int) (int, error) {
	for page := range pages {
		if err := scan(ctx); err != nil {
			return page, err
		}
		fmt.Println("Scanned page", page+1)
	}
	return pages, nil
}

func main() {
	ctx, cancel := context.WithTimeout(
		context.Background(), 500*time.Millisecond)
	defer cancel()

	done, err := scanBook(ctx, 10)
	fmt.Println("Pages finished:", done)
	if errors.Is(err, context.DeadlineExceeded) {
		fmt.Println("The library closes")
	}
}
