// Package pickup knows when the courier comes to the shop.
package pickup

import "time"

// bandung is seven hours before UTC, without summer time.
var bandung = time.FixedZone("WIB", 7*60*60)

// Next returns when the courier comes next. It comes from Monday to Saturday at
// 16:00 in Bandung. Who is ready at exactly 16:00 is too late for this day.
// It doesn't matter in which time zone now is.
func Next(now time.Time) time.Time {
	year, month, day := now.In(bandung).Date()
	for {
		next := time.Date(year, month, day, 9, 0, 0, 0, time.UTC) // 16:00 in Bandung
		if next.After(now) && next.Weekday() != time.Sunday {
			return next
		}
		day++
	}
}
