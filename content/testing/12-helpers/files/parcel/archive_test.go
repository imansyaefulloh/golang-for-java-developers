package parcel_test

import (
	"errors"
	"io/fs"
	"testing"

	"example.com/resi/parcel"
)

func TestArchive(t *testing.T) {
	archive := openArchive(t)
	label := parcel.Label{Number: "RSI123456782", Grams: 1200}
	save(t, archive, label)

	if got := load(t, archive, label.Number); got != label.Text() {
		t.Errorf("loaded %q, want %q", got, label.Text())
	}
}

func TestArchiveKeepsTheFirstLabel(t *testing.T) {
	archive := openArchive(t)
	first := parcel.Label{Number: "RSI123456782", Grams: 1200}
	save(t, archive, first)

	err := archive.Save(parcel.Label{Number: first.Number, Grams: 5000})
	if !errors.Is(err, fs.ErrExist) {
		t.Errorf("saving a number twice: error %v, want %v", err, fs.ErrExist)
	}
	if got := load(t, archive, first.Number); got != first.Text() {
		t.Errorf("the first label became %q", got)
	}
}

func TestArchiveUnknownNumber(t *testing.T) {
	_, err := openArchive(t).Load("RSI123456782")
	if !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("error %v, want %v", err, fs.ErrNotExist)
	}
}
