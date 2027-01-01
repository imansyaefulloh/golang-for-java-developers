package parcel

import (
	"errors"
	"reflect"
	"testing"
)

func TestReadAddress(t *testing.T) {
	got, err := ReadAddress("Sari Dewi\n\n Bandung \n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := Address{"Sari Dewi", []string{"Bandung"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestReadAddressIncomplete(t *testing.T) {
	_, err := ReadAddress("Sari Dewi")
	if !errors.Is(err, ErrIncomplete) {
		t.Errorf("error %v, want %v", err, ErrIncomplete)
	}
}
