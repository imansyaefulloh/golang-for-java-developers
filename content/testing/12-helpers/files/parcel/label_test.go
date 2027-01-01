package parcel_test

import (
	"flag"
	"os"
	"path/filepath"
	"testing"

	"example.com/resi/parcel"
	"github.com/google/go-cmp/cmp"
)

var update = flag.Bool("update", false, "write the golden files again")

func TestLabelText(t *testing.T) {
	shop := parcel.Address{Name: "Toko Melati", Lines: []string{"Jalan Merdeka 10", "Bandung"}}
	tests := map[string]parcel.Label{
		"standard": {
			Number: "RSI123456782",
			From:   shop,
			To:     parcel.Address{Name: "Sari Dewi", Lines: []string{"Jalan Kenanga 5", "Yogyakarta"}},
			Grams:  1200,
		},
		"long": {
			Number: "RSI409173267",
			From:   shop,
			To: parcel.Address{
				Name:  "Perpustakaan Daerah Kabupaten Gunungkidul",
				Lines: []string{"Jalan Ki Hajar Dewantara 128", "Gedung B, lantai 2, sebelah café", "Gunungkidul, DI Yogyakarta"},
			},
			Grams:   30_000,
			Express: true,
		},
	}
	for name, label := range tests {
		t.Run(name, func(t *testing.T) {
			checkGolden(t, filepath.Join("testdata", name+".txt"), label.Text())
		})
	}
}

// checkGolden compares a text with a file, or writes the file if -update is set.
func checkGolden(t *testing.T, path, got string) {
	t.Helper()
	if *update {
		if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
		t.Logf("wrote %s", path)
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(string(want), got); diff != "" {
		t.Errorf("%s is different (-want +got):\n%s", path, diff)
	}
}
