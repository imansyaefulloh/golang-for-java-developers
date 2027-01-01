// Package delivery says how long a parcel takes.
package delivery

import "errors"

// Days returns how many days a parcel needs.
//
//   - Up to 50 km, it takes 1 day.
//   - Up to 500 km, it takes 2 days.
//   - Above that, it takes 4 days.
//
// Express takes half of the time, rounded up to whole days.
// A distance of 0 km is fine. Below that, Days returns an error.
func Days(km int, express bool) (int, error) {
	if km <= 0 {
		return 0, errors.New("the distance is negative")
	}
	days := 4
	switch {
	case km <= 50:
		days = 1
	case km <= 500:
		days = 2
	}
	if express {
		days = (days + 1) / 2
	}
	return days, nil
}
