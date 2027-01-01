package couriertest_test

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"testing/synctest"

	"example.com/resi/courier"
	"example.com/resi/courier/couriertest"
	"example.com/resi/notice"
	"example.com/resi/parcel"
)

// If one of these changes, this file doesn't compile.
var (
	_ notice.Tracker = (*couriertest.Courier)(nil)
	_ notice.Tracker = (*courier.Client)(nil)
)

func Example() {
	c := couriertest.New()
	number, err := c.Create(context.Background(), parcel.Label{
		From:  parcel.Address{Name: "Toko Melati", Lines: []string{"Bandung"}},
		To:    parcel.Address{Name: "Sari Dewi", Lines: []string{"Yogyakarta"}},
		Grams: 1200,
	})
	if err != nil {
		fmt.Println(err)
		return
	}
	c.Move(number, "Yogyakarta", "delivered")

	p, err := c.Track(context.Background(), number)
	fmt.Println(p.Status, err)
	// Output: delivered <nil>
}

func TestBreak(t *testing.T) {
	for _, want := range []error{courier.ErrKey, courier.ErrBusy, courier.ErrUnavailable} {
		synctest.Test(t, func(t *testing.T) { // The client tries again after some errors.
			c := couriertest.New()
			for name, api := range map[string]api{"fake": c, "client": couriertest.NewClient(t, c)} {
				c.Break(want)
				if _, err := api.Track(t.Context(), "RSI123456782"); !errors.Is(err, want) {
					t.Errorf("%s: Track returned %v, want %v", name, err, want)
				}
				if _, err := api.Create(t.Context(), good); !errors.Is(err, want) {
					t.Errorf("%s: Create returned %v, want %v", name, err, want)
				}
				c.Break(nil)
				if _, err := api.Create(t.Context(), good); err != nil {
					t.Errorf("%s: still broken: %v", name, err)
				}
			}
		})
	}
}
