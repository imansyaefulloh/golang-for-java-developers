package limit

import (
	"fmt"
	"testing"
	"testing/synctest"
	"time"
)

func TestRunsPerWindow(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		visitors := New(20, 5*time.Minute, 2)
		for i := range 20 {
			done, _, ok := visitors.Start("203.0.113.7")
			if !ok {
				t.Fatalf("run %d was refused", i+1)
			}
			done()
			time.Sleep(time.Second)
		}
		_, wait, ok := visitors.Start("203.0.113.7")
		if ok || wait != 5*time.Minute-20*time.Second {
			t.Errorf("run 21: ok = %t, wait = %s, want a refusal until the first run is 5 minutes old", ok, wait)
		}
		if _, _, ok := visitors.Start("203.0.113.8"); !ok {
			t.Error("another visitor was refused")
		}
		time.Sleep(wait)
		if _, _, ok := visitors.Start("203.0.113.7"); !ok {
			t.Error("still refused after waiting as told")
		}
		if _, _, ok := visitors.Start("203.0.113.7"); ok {
			t.Error("two runs were allowed after waiting for one")
		}
	})
}

func TestRunsAtOnce(t *testing.T) {
	visitors := New(20, 5*time.Minute, 2)
	first, _, _ := visitors.Start("203.0.113.7")
	if _, _, ok := visitors.Start("203.0.113.7"); !ok {
		t.Error("the second run was refused")
	}
	if _, wait, ok := visitors.Start("203.0.113.7"); ok || wait <= 0 {
		t.Errorf("the third run: ok = %t, wait = %s", ok, wait)
	}
	first()
	first() // Calling it again must not free another place.
	if _, _, ok := visitors.Start("203.0.113.7"); !ok {
		t.Error("refused although a run ended")
	}
	if _, _, ok := visitors.Start("203.0.113.7"); ok {
		t.Error("a third run was allowed")
	}
}

func TestRefusedRunsDontCount(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		visitors := New(3, time.Minute, 1)
		done, _, _ := visitors.Start("203.0.113.7")
		for range 10 {
			visitors.Start("203.0.113.7")
		}
		done()
		if _, _, ok := visitors.Start("203.0.113.7"); !ok {
			t.Error("refused runs used up the limit")
		}
	})
}

func TestWhoIsOneVisitor(t *testing.T) {
	tests := []struct {
		a, b string
		same bool
	}{
		{"203.0.113.7", "203.0.113.7", true},
		{"203.0.113.7", "203.0.113.8", false},
		{"203.0.113.7", "::ffff:203.0.113.7", true},
		{"2001:db8:1:2::1", "2001:db8:1:2:ffff:ffff:ffff:ffff", true},
		{"2001:db8:1:2::1", "2001:db8:1:3::1", false},
		{"fe80::1%eth0", "fe80::2%eth1", true},
		{"nonsense", "other nonsense", true},
	}
	for _, test := range tests {
		visitors := New(1, time.Minute, 1)
		visitors.Start(test.a)
		if _, _, ok := visitors.Start(test.b); ok == test.same {
			t.Errorf("%s and %s: same visitor = %t, want %t", test.a, test.b, !ok, test.same)
		}
	}
}

func TestOldVisitorsAreForgotten(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		visitors := New(20, 5*time.Minute, 2)
		busy, _, _ := visitors.Start("198.51.100.1")
		for i := range 200 {
			done, _, _ := visitors.Start(fmt.Sprintf("203.0.113.%d", i))
			done()
		}
		time.Sleep(6 * time.Minute)
		visitors.Start("192.0.2.1")
		if got := visitors.known(); got != 2 {
			t.Errorf("%d visitors are remembered, want the new one and the busy one", got)
		}
		busy()
	})
}
