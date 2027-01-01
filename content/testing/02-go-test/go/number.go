// Package parcel knows the rules for parcels.
package parcel

import "strings"

// Valid reports whether a text looks like a tracking
// number: RSI and nine digits.
func Valid(number string) bool {
	digits, found := strings.CutPrefix(number, "RSI")
	if !found || len(digits) != 9 {
		return false
	}
	for _, c := range digits {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}
