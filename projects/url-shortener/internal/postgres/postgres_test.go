package postgres

import (
	"os"
	"testing"

	"example.com/url-shortener/internal/link"
	"example.com/url-shortener/internal/storetest"
)

func open(t *testing.T) *Store {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL is not set, so there is no database to test with")
	}
	store, err := Open(t.Context(), url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(store.Close)
	return store
}

func TestStore(t *testing.T) {
	storetest.Run(t, open(t))
}

func TestLinksSurviveARestart(t *testing.T) {
	first := open(t)
	code := link.NewCode()
	if _, err := first.Add(t.Context(), code, "https://go.dev"); err != nil {
		t.Fatal(err)
	}
	first.Close()
	if got, err := open(t).Get(t.Context(), code); err != nil || got.URL != "https://go.dev" {
		t.Errorf("Get returned %+v, %v", got, err)
	}
}

func TestUnreachableDatabase(t *testing.T) {
	if store, err := Open(t.Context(), "postgres://127.0.0.1:1/none?connect_timeout=2"); err == nil {
		store.Close()
		t.Error("Open returned no error")
	}
}
