package main

import (
	"strings"
	"testing"
	"time"
)

// at returns a time in Bandung, such as "4 Jan 2027 23:30".
func at(t *testing.T, text string) time.Time {
	t.Helper()
	moment, err := time.ParseInLocation("2 Jan 2006 15:04", text, shopZone)
	if err != nil {
		t.Fatal(err)
	}
	return moment
}

func TestLate(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		sent    string
		express bool
		now     string
		want    bool
	}{
		"end of the third day":          {"4 Jan 2027 10:00", false, "7 Jan 2027 23:59", false},
		"start of the fourth day":       {"4 Jan 2027 10:00", false, "8 Jan 2027 00:00", true},
		"sent early, third day":         {"4 Jan 2027 00:30", false, "7 Jan 2027 23:59", false},
		"sent early, fourth day":        {"4 Jan 2027 00:30", false, "8 Jan 2027 00:00", true},
		"sent before midnight, third":   {"4 Jan 2027 23:30", false, "7 Jan 2027 23:59", false},
		"sent before midnight, fourth":  {"4 Jan 2027 23:30", false, "8 Jan 2027 00:00", true},
		"express, end of the next day":  {"4 Jan 2027 10:00", true, "5 Jan 2027 23:59", false},
		"express, the day after it":     {"4 Jan 2027 10:00", true, "6 Jan 2027 00:00", true},
		"over the end of a month":       {"30 Jan 2027 10:00", false, "2 Feb 2027 23:59", false},
		"after the end of a month":      {"30 Jan 2027 10:00", false, "3 Feb 2027 00:00", true},
		"sent a moment ago, never late": {"4 Jan 2027 10:00", false, "4 Jan 2027 10:00", false},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			p := newShipment(func(p *shipment) { p.Created = at(t, test.sent).UTC(); p.Express = test.express })
			now := at(t, test.now)
			for _, now := range []time.Time{now, now.UTC()} { // It is the same moment.
				if got := p.late(now); got != test.want {
					t.Errorf("late at %v is %t, want %t", now, got, test.want)
				}
			}
			p.Status = "delivered"
			if p.late(now) {
				t.Error("a delivered parcel is late")
			}
		})
	}
}

func TestLatePage(t *testing.T) {
	t.Parallel()
	a, _ := newApp()
	if err := a.store.Add(t.Context(), newShipment()); err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		now  string
		want bool
	}{
		{"7 Jan 2027 23:59", false},
		{"8 Jan 2027 00:00", true},
	} {
		a.now = func() time.Time { return at(t, test.now) }
		page := a.visit("GET", "/late", "").Body.String()
		if got := strings.Contains(page, "RSI123456782"); got != test.want {
			t.Errorf("on %s, the page shows the parcel: %t, want %t", test.now, got, test.want)
		}
	}
}
