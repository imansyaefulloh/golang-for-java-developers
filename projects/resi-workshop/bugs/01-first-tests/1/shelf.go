// Package shelf says where a parcel waits in the shop.
package shelf

import "errors"

// Find returns the shelf and the place for a tracking number.
// The last digit but one is the shelf, and the last digit is the
// place: RSI123456782 is on shelf 8, at place 2.
//
// It returns an error if the text has fewer than two characters,
// or if one of its last two characters isn't a digit.
func Find(number string) (shelf, place int, err error) {
	if len(number) < 2 {
		return 0, 0, errors.New("the number is too short")
	}
	p, s := number[len(number)-2], number[len(number)-1]
	if !isDigit(s) || !isDigit(p) {
		return 0, 0, errors.New("the number must end with two digits")
	}
	return int(s - '0'), int(p - '0'), nil
}

func isDigit(c byte) bool { return c >= '0' && c <= '9' }
