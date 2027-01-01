package history_test

import (
	"fmt"
	"testing"

	history "resi-workshop/hunts/03-tests-that-explain"
)

func Example() {
	var log history.Log
	log.Add("stored")
	log.Add("stored")
	log.Add("on the way")
	log.Add("stored")
	fmt.Println(log.All())
	// Output: [stored on the way stored]
}

func TestEmpty(t *testing.T) {
	var log history.Log
	if got := log.Last(); got != "" {
		t.Errorf("Last of an empty log = %q, want nothing", got)
	}
}

func TestAllIsACopy(t *testing.T) {
	var log history.Log
	log.Add("stored")
	log.All()[0] = "lost"
	if got := log.Last(); got != "stored" {
		t.Errorf("after changing the result of All, Last = %q, want %q", got, "stored")
	}
}
