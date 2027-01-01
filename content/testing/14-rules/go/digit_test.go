package parcel

import (
	"fmt"
	"math/rand/v2"
	"testing"
)

// Each digit that is typed wrong changes the check digit.
func TestEveryTypoIsFound(t *testing.T) {
	random := rand.New(rand.NewPCG(1, 2))
	for range 1000 {
		digits := fmt.Sprintf("%08d", random.IntN(1e8))
		for i := range digits {
			checkTypos(t, digits, i)
		}
	}
}

// checkTypos tries all wrong digits at one position.
func checkTypos(t *testing.T, digits string, i int) {
	t.Helper()
	for wrong := '0'; wrong <= '9'; wrong++ {
		typo := digits[:i] + string(wrong) + digits[i+1:]
		if typo == digits {
			continue
		}
		if checkDigit(typo) == checkDigit(digits) {
			t.Fatalf("%s and %s have the same digit",
				digits, typo)
		}
	}
}
