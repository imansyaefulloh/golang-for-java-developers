package parcel_test

import (
	"os"
	"strings"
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

// A letter of 49 g must not weigh 0.0 kg.
func TestLabelWeight(t *testing.T) {
	for grams, want := range map[int]string{1: "1 g", 49: "49 g", 999: "999 g", 1000: "1.0 kg", 30_000: "30.0 kg"} {
		text := parcel.Label{Number: "RSI123456782", Grams: grams}.Text()
		if !strings.HasSuffix(text, " "+want+"\n") {
			t.Errorf("%d grams: the label doesn't end with %q:\n%s", grams, want, text)
		}
	}
}
