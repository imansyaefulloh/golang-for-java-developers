package parcel_test

import (
	"os"
	"testing"

	"example.com/resi/parcel"
	"github.com/google/go-cmp/cmp"
)

func TestLabelText(t *testing.T) {
	label := parcel.Label{
		Number: "RSI123456782",
		From:   parcel.Address{Name: "Toko Melati", Lines: []string{"Jalan Merdeka 10", "Bandung"}},
		To:     parcel.Address{Name: "Sari Dewi", Lines: []string{"Jalan Kenanga 5", "Yogyakarta"}},
		Grams:  1200,
	}
	want, err := os.ReadFile("testdata/standard.txt")
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(string(want), label.Text()); diff != "" {
		t.Errorf("wrong label (-want +got):\n%s", diff)
	}
}
