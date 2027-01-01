package delivery

import "testing"

func TestDays(t *testing.T) {
	tests := []struct {
		name    string
		km      int
		express bool
		want    int
	}{
		{"same building", 0, false, 1},
		{"last of 1 day", 50, false, 1},
		{"first of 2 days", 51, false, 2},
		{"last of 2 days", 500, false, 2},
		{"first of 4 days", 501, false, 4},
		{"express near", 50, true, 1},
		{"express middle", 500, true, 1},
		{"express far", 501, true, 2},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := Days(test.km, test.express)
			if err != nil {
				t.Fatalf("Days(%d, %t) returned an error: %v", test.km, test.express, err)
			}
			if got != test.want {
				t.Errorf("Days(%d, %t) = %d, want %d", test.km, test.express, got, test.want)
			}
		})
	}
}

func TestDaysNegative(t *testing.T) {
	if got, err := Days(-1, false); err == nil {
		t.Errorf("Days(-1, false) = %d, want an error", got)
	}
}
