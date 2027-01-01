package parcel

import "testing"

func TestCheckDigit(t *testing.T) {
	tests := []struct {
		name, digits string
		want         byte
	}{
		{"zeros", "00000000", '0'},
		{"only the last digit", "00000001", '8'},
		{"a double above 9", "00000005", '9'},
		{"only the digit before", "00000010", '9'},
		{"all positions", "12345678", '2'},
		{"a sum that ends in 0", "31415926", '0'},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := checkDigit(test.digits)
			if got != test.want {
				t.Errorf("checkDigit(%q) = %c, want %c",
					test.digits, got, test.want)
			}
		})
	}
}
