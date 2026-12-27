// Package storetest contains the tests that every link.Store must pass.
package storetest

import (
	"errors"
	"sync"
	"testing"
	"time"

	"example.com/url-shortener/internal/link"
)

// Run tests a store. It adds links with new codes, so the store needn't be empty.
func Run(t *testing.T, store link.Store) {
	t.Run("add and get", func(t *testing.T) {
		code := link.NewCode()
		added, err := store.Add(t.Context(), code, "https://go.dev/doc")
		if err != nil {
			t.Fatal(err)
		}
		if added.Code != code || added.URL != "https://go.dev/doc" || added.Visits != 0 {
			t.Errorf("Add returned %+v", added)
		}
		if age := time.Since(added.CreatedAt).Abs(); age > time.Minute {
			t.Errorf("CreatedAt is %v away from now", age)
		}
		got, err := store.Get(t.Context(), code)
		if err != nil {
			t.Fatal(err)
		}
		if !got.CreatedAt.Equal(added.CreatedAt) {
			t.Errorf("CreatedAt changed from %v to %v", added.CreatedAt, got.CreatedAt)
		}
		got.CreatedAt = added.CreatedAt
		if got != added {
			t.Errorf("Get returned %+v, want %+v", got, added)
		}
	})

	t.Run("a taken code keeps its link", func(t *testing.T) {
		code := link.NewCode()
		if _, err := store.Add(t.Context(), code, "https://go.dev/1"); err != nil {
			t.Fatal(err)
		}
		if _, err := store.Add(t.Context(), code, "https://go.dev/2"); !errors.Is(err, link.ErrCodeTaken) {
			t.Errorf("the second Add returned %v, want ErrCodeTaken", err)
		}
		if got, err := store.Get(t.Context(), code); err != nil || got.URL != "https://go.dev/1" {
			t.Errorf("Get returned %+v, %v", got, err)
		}
	})

	t.Run("unknown code", func(t *testing.T) {
		if _, err := store.Get(t.Context(), "missing"); !errors.Is(err, link.ErrNotFound) {
			t.Errorf("Get returned %v, want ErrNotFound", err)
		}
		if _, err := store.Visit(t.Context(), "missing"); !errors.Is(err, link.ErrNotFound) {
			t.Errorf("Visit returned %v, want ErrNotFound", err)
		}
	})

	t.Run("visits at the same time all count", func(t *testing.T) {
		code := link.NewCode()
		if _, err := store.Add(t.Context(), code, "https://go.dev"); err != nil {
			t.Fatal(err)
		}
		var wg sync.WaitGroup
		for range 50 {
			wg.Go(func() {
				if l, err := store.Visit(t.Context(), code); err != nil || l.URL != "https://go.dev" {
					t.Errorf("Visit returned %+v, %v", l, err)
				}
			})
		}
		wg.Wait()
		if got, err := store.Get(t.Context(), code); err != nil || got.Visits != 50 {
			t.Errorf("Get returned %+v, %v, want 50 visits", got, err)
		}
	})

	t.Run("ping", func(t *testing.T) {
		if err := store.Ping(t.Context()); err != nil {
			t.Error(err)
		}
	})
}
