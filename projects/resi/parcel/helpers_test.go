package parcel_test

import (
	"testing"

	"example.com/resi/parcel"
)

// newLabel returns a label that is fine, after some changes.
func newLabel(changes ...func(*parcel.Label)) parcel.Label {
	label := parcel.Label{
		Number: "RSI123456782",
		From:   parcel.Address{Name: "Toko Melati", Lines: []string{"Jalan Merdeka 10", "Bandung"}},
		To:     parcel.Address{Name: "Sari Dewi", Lines: []string{"Jalan Kenanga 5", "Yogyakarta"}},
		Grams:  1200,
	}
	for _, change := range changes {
		change(&label)
	}
	return label
}

// openArchive returns an empty archive, which is closed and deleted after the test.
func openArchive(t *testing.T) *parcel.Archive {
	t.Helper()
	archive, err := parcel.OpenArchive(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := archive.Close(); err != nil {
			t.Error(err)
		}
	})
	return archive
}

func save(t *testing.T, archive *parcel.Archive, label parcel.Label) {
	t.Helper()
	if err := archive.Save(label); err != nil {
		t.Fatal(err)
	}
}

func load(t *testing.T, archive *parcel.Archive, number string) string {
	t.Helper()
	text, err := archive.Load(number)
	if err != nil {
		t.Fatal(err)
	}
	return text
}
