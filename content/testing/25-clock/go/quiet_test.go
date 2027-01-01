package notice

import (
	"testing"
	"time"
)

func TestMaySend(t *testing.T) {
	tests := map[string]bool{
		"06:59": false,
		"07:00": true,
		"20:59": true,
		"21:00": false,
	}
	for clock, want := range tests {
		now, err := time.Parse("15:04", clock)
		if err != nil {
			t.Fatal(err)
		}
		service := Service{func() time.Time { return now }}
		if got := service.MaySend(); got != want {
			t.Errorf("at %s: %t, want %t", clock, got, want)
		}
	}
}
