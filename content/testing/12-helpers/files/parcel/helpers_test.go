package parcel_test

import (
	"testing"

	"example.com/resi/parcel"
)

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
