package parcel_test

import (
	"testing"

	"example.com/resi/parcel"
)

func TestPrice(t *testing.T) {
	tests := []struct {
		name        string
		grams, want int
	}{
		{"lightest", 1, 5},
		{"just below 1 kg", 999, 5},
		{"1 kg", 1000, 5},
		{"just above 1 kg", 1001, 10},
		{"2 kg", 2000, 10},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := parcel.Price(test.grams); got != test.want {
				t.Errorf("Price(%d) = %d, want %d", test.grams, got, test.want)
			}
		})
	}
}
