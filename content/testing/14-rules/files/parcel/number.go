// Package parcel knows the rules for parcels.
package parcel

import (
	"errors"
	"strings"
	"unicode"
)

// Parse checks a tracking number, such as RSI123456782.
// It accepts spaces and lowercase letters, and returns
// the number without them.
func Parse(text string) (string, error) {
	number := strings.ReplaceAll(text, " ", "")
	for _, c := range number {
		// Some foreign letters become S or I in capitals.
		if c > unicode.MaxASCII {
			return "", errors.New("a number has only letters from A to Z")
		}
	}
	number = strings.ToUpper(number)
	digits, found := strings.CutPrefix(number, "RSI")
	if !found {
		return "", errors.New("a number starts with RSI")
	}
	if len(digits) != 9 {
		return "", errors.New("RSI needs 9 digits after it")
	}
	for _, c := range digits {
		if c < '0' || c > '9' {
			return "", errors.New("only digits follow RSI")
		}
	}
	if digits[8] != checkDigit(digits[:8]) {
		return "", errors.New("the check digit is wrong")
	}
	return number, nil
}
