package parcel_test

import (
	"errors"
	"testing"

	"example.com/resi/parcel"
)

func TestLabelCheck(t *testing.T) {
	tests := []struct {
		name   string
		change func(*parcel.Label)
		want   error
	}{
		{"usual", func(l *parcel.Label) {}, nil},
		{"lightest", func(l *parcel.Label) { l.Grams = 1 }, nil},
		{"no weight", func(l *parcel.Label) { l.Grams = 0 }, parcel.ErrWeight},
		{"heaviest", func(l *parcel.Label) { l.Grams = 30_000 }, nil},
		{"too heavy", func(l *parcel.Label) { l.Grams = 30_001 }, parcel.ErrWeight},
		{"wrong number", func(l *parcel.Label) { l.Number = "RSI123456783" }, parcel.ErrNumber},
		{"sender without a name", func(l *parcel.Label) { l.From.Name = "" }, parcel.ErrIncomplete},
		{"recipient without a street", func(l *parcel.Label) { l.To.Lines = nil }, parcel.ErrIncomplete},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			label := newLabel(test.change)
			if err := label.Check(); !errors.Is(err, test.want) {
				t.Errorf("Check() = %v, want %v", err, test.want)
			}
		})
	}
}

func TestLabelCheckFindsAllProblems(t *testing.T) {
	err := parcel.Label{}.Check()
	for _, want := range []error{parcel.ErrNumber, parcel.ErrWeight, parcel.ErrIncomplete} {
		if !errors.Is(err, want) {
			t.Errorf("Check() of an empty label = %v, want also %v", err, want)
		}
	}
}
