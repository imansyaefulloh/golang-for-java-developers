package numbertest

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// fakeT remembers the messages instead of failing.
type fakeT struct{ messages []string }

func (f *fakeT) Helper() {}

func (f *fakeT) Errorf(format string, args ...any) {
	f.messages = append(f.messages, fmt.Sprintf(format, args...))
}

func TestSame(t *testing.T) {
	tests := []struct {
		name      string
		got, want []string
		named     []string // the numbers in the messages
	}{
		{"nothing", nil, []string{}, nil},
		{"another order", []string{"RSI2", "RSI1", "RSI2"}, []string{"RSI1", "RSI2", "RSI2"}, nil},
		{"missing", []string{"RSI1"}, []string{"RSI1", "RSI2"}, []string{"RSI2"}},
		{"too much", []string{"RSI1", "RSI2"}, []string{"RSI1"}, []string{"RSI2"}},
		{"both", []string{"RSI1", "RSI3"}, []string{"RSI2", "RSI3"}, []string{"RSI1", "RSI2"}},
		{"twice instead of once", []string{"RSI1", "RSI1"}, []string{"RSI1"}, []string{"RSI1"}},
		{"once instead of twice", []string{"RSI1"}, []string{"RSI1", "RSI1"}, []string{"RSI1"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			gotBefore, wantBefore := slices.Clone(test.got), slices.Clone(test.want)
			var fake fakeT
			Same(&fake, test.got, test.want)

			all := strings.Join(fake.messages, "\n")
			if len(test.named) == 0 && len(fake.messages) > 0 {
				t.Errorf("the lists are the same, but the messages are\n%s", all)
			}
			for _, number := range test.named {
				if !strings.Contains(all, number) {
					t.Errorf("no message names %s:\n%s", number, all)
				}
			}
			if !slices.Equal(test.got, gotBefore) || !slices.Equal(test.want, wantBefore) {
				t.Errorf("the lists became %v and %v", test.got, test.want)
			}
		})
	}
}
