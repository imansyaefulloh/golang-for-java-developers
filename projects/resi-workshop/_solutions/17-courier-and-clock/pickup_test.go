package pickup

import (
	"testing"
	"time"
)

func TestNext(t *testing.T) {
	for now, want := range map[string]string{ // 4 January 2027 is a Monday.
		"2027-01-04T09:00:00+07:00": "2027-01-04T16:00:00+07:00",
		"2027-01-04T15:59:59+07:00": "2027-01-04T16:00:00+07:00",
		"2027-01-04T16:00:00+07:00": "2027-01-05T16:00:00+07:00",
		"2027-01-08T20:00:00+07:00": "2027-01-09T16:00:00+07:00", // Friday evening
		"2027-01-09T10:00:00+07:00": "2027-01-09T16:00:00+07:00", // Saturday
		"2027-01-09T20:00:00+07:00": "2027-01-11T16:00:00+07:00", // Saturday evening
		"2027-01-10T10:00:00+07:00": "2027-01-11T16:00:00+07:00", // Sunday
		"2027-01-30T20:00:00+07:00": "2027-02-01T16:00:00+07:00", // the end of a month
		"2027-01-04T10:00:00Z":      "2027-01-05T16:00:00+07:00", // 17:00 in Bandung
		"2027-01-09T23:00:00Z":      "2027-01-11T16:00:00+07:00", // already Sunday in Bandung
	} {
		at, err := time.Parse(time.RFC3339, now)
		if err != nil {
			t.Fatal(err)
		}
		if got := Next(at).In(bandung).Format(time.RFC3339); got != want {
			t.Errorf("Next(%s) = %s, want %s", now, got, want)
		}
	}
}
