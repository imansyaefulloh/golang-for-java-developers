// Package pickup knows when the courier comes to the shop.
package pickup

import "time"

// bandung is seven hours before UTC, without summer time.
var bandung = time.FixedZone("WIB", 7*60*60)

// Next returns when the courier comes next. It comes from Monday to Saturday at
// 16:00 in Bandung. Who is ready at exactly 16:00 is too late for this day.
// It doesn't matter in which time zone now is.
func Next(now time.Time) time.Time {
	now = now.In(bandung)
	next := time.Date(now.Year(), now.Month(), now.Day(), 16, 0, 0, 0, bandung)
	if !now.Before(next) {
		next = next.AddDate(0, 0, 1)
	}
	for next.Weekday() == time.Saturday || next.Weekday() == time.Sunday {
		next = next.AddDate(0, 0, 1)
	}
	return next
}
