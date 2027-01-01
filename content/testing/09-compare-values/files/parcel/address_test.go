package parcel_test

import (
	"errors"
	"testing"

	"example.com/resi/parcel"
	"github.com/google/go-cmp/cmp"
)

func TestReadAddress(t *testing.T) {
	got, err := parcel.ReadAddress("  Sari Dewi\n\nJalan Melati 5 \nBandung\n")
	if err != nil {
		t.Fatalf("ReadAddress returned an error: %v", err)
	}
	want := parcel.Address{
		Name:  "Sari Dewi",
		Lines: []string{"Jalan Melati 5", "Bandung"},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("ReadAddress: wrong address (-want +got):\n%s", diff)
	}
}

func TestReadAddressIncomplete(t *testing.T) {
	for _, text := range []string{"", "\n \n", "Sari Dewi\n"} {
		_, err := parcel.ReadAddress(text)
		if !errors.Is(err, parcel.ErrIncomplete) {
			t.Errorf("ReadAddress(%q): error %v, want %v", text, err, parcel.ErrIncomplete)
		}
	}
}
