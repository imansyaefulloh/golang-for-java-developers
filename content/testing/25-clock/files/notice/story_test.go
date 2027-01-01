package notice_test

import (
	"testing"

	"example.com/resi/courier/couriertest"
	"example.com/resi/notice"
	"example.com/resi/parcel"
	"github.com/google/go-cmp/cmp"
)

// A parcel travels, and its customer hears about each step once.
func TestStoryOfParcel(t *testing.T) {
	fake := couriertest.New()
	number, err := fake.Create(t.Context(), parcel.Label{
		From:  parcel.Address{Name: "Toko Melati", Lines: []string{"Bandung"}},
		To:    parcel.Address{Name: "Sari Dewi", Lines: []string{"Yogyakarta"}},
		Grams: 1200,
	})
	if err != nil {
		t.Fatal(err)
	}
	var out outbox
	service := notice.New(fake, &out, at(12, 0))
	update := func() {
		t.Helper()
		if err := service.Update(t.Context(), number, "0812"); err != nil {
			t.Fatal(err)
		}
	}

	update()
	fake.Move(number, "Bandung", "on the way")
	update()
	update() // No news
	fake.Move(number, "Yogyakarta", "delivered")
	update()

	want := []message{
		{"0812", "Your parcel " + number + ": announced"},
		{"0812", "Your parcel " + number + ": on the way"},
		{"0812", "Your parcel " + number + ": delivered"},
	}
	if diff := cmp.Diff(want, out.sent); diff != "" {
		t.Errorf("wrong messages (-want +got):\n%s", diff)
	}
}
