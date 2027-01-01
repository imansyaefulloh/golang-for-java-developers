package numbertest

import (
	"maps"
	"slices"
	"strings"
)

// T is the part of *testing.T that this package needs.
type T interface {
	Helper()
	Errorf(format string, args ...any)
}

// Same lets a test fail if two lists don't contain the same numbers.
func Same(t T, got, want []string) {
	t.Helper()
	count := map[string]int{}
	for _, number := range got {
		count[number]++
	}
	for _, number := range want {
		count[number]--
	}
	var problems []string
	for _, number := range slices.Sorted(maps.Keys(count)) {
		if count[number] != 0 {
			problems = append(problems, number)
		}
	}
	if len(problems) > 0 {
		t.Errorf("the lists differ in %s", strings.Join(problems, ", "))
	}
}
