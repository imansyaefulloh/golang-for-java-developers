package parcel_test

import (
	"fmt"
	"testing"

	"example.com/resi/parcel"
)

// Of ten possible check digits, exactly one is right, for two million numbers.
func TestEveryNumberHasOneCheckDigit(t *testing.T) {
	if testing.Short() {
		t.Skip("slow: tries twenty million numbers")
	}
	t.Parallel()
	for n := range 2_000_000 {
		text := []byte(fmt.Sprintf("RSI%08d0", n))
		right := 0
		for digit := byte('0'); digit <= '9'; digit++ {
			text[len(text)-1] = digit
			if _, err := parcel.Parse(string(text)); err == nil {
				right++
			}
		}
		if right != 1 {
			t.Fatalf("RSI%08d has %d check digits, want 1", n, right)
		}
	}
}
