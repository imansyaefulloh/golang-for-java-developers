// Package numbertest has help for tests with tracking numbers.
package numbertest

import "slices"

// T is the part of *testing.T that this package needs.
type T interface {
	Helper()
	Errorf(format string, args ...any)
}

// Same lets a test fail if two lists don't contain the same numbers.
//
//   - The order doesn't matter, but how often a number is there does.
//   - The messages name each number that is missing in got, and each one that
//     is too much. How many messages there are isn't promised.
//   - The lists stay as they are.
func Same(t T, got, want []string) {
	t.Helper()
	extra := slices.Clone(got)
	for _, number := range want {
		i := slices.Index(extra, number)
		if i < 0 {
			t.Errorf("%s is missing", number)
			continue
		}
		extra = slices.Delete(extra, i, i+1)
	}
	for _, number := range extra {
		t.Errorf("%s is too much", number)
	}
}
