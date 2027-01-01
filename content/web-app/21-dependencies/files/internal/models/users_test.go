package models

import (
	"sync"
	"testing"
)

func TestManyUsersAtOnce(t *testing.T) {
	var users Users
	var wg sync.WaitGroup
	for range 100 {
		wg.Go(func() {
			if err := users.Add("dewi@mail.example"); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	if got := users.Count(); got != 100 {
		t.Errorf("%d users, want 100", got)
	}
}
