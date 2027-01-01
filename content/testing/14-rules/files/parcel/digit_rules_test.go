package parcel

import (
	"fmt"
	"math/rand/v2"
	"testing"
)

// randomNumbers calls f with the first eight digits of many tracking numbers.
func randomNumbers(t *testing.T, f func(digits string)) {
	t.Helper()
	seed := rand.Uint64()
	t.Logf("seed %d", seed)
	random := rand.New(rand.NewPCG(seed, 0))
	for range 1000 {
		f(fmt.Sprintf("%08d", random.IntN(100_000_000)))
	}
}

func TestEveryWrongDigitIsFound(t *testing.T) {
	randomNumbers(t, func(digits string) {
		for i := range digits {
			for wrong := byte('0'); wrong <= '9'; wrong++ {
				typo := digits[:i] + string(wrong) + digits[i+1:]
				if typo != digits && checkDigit(typo) == checkDigit(digits) {
					t.Fatalf("%s and %s have the same check digit", digits, typo)
				}
			}
		}
	})
}

func TestSwappedDigitsAreFound(t *testing.T) {
	randomNumbers(t, func(digits string) {
		for i := range len(digits) - 1 {
			a, b := digits[i], digits[i+1]
			if a == b || a == '0' && b == '9' || a == '9' && b == '0' {
				continue // The algorithm can't tell 09 from 90.
			}
			typo := digits[:i] + string([]byte{b, a}) + digits[i+2:]
			if checkDigit(typo) == checkDigit(digits) {
				t.Fatalf("%s and %s have the same check digit", digits, typo)
			}
		}
	})
}
