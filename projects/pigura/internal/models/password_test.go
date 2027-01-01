package models

import (
	"strings"
	"testing"
)

func TestPassword(t *testing.T) {
	const password = "correct horse"
	first, err := HashPassword(password)
	if err != nil {
		t.Fatal(err)
	}
	second, err := HashPassword(password)
	if err != nil {
		t.Fatal(err)
	}
	if first == second || strings.Contains(first, password) {
		t.Errorf("hashes are %q and %q", first, second)
	}
	tests := []struct {
		hash, password string
		want           bool
	}{
		{first, password, true},
		{second, password, true},
		{first, "Correct horse", false},
		{first, "", false},
	}
	for _, tt := range tests {
		if got, err := CheckPassword(tt.hash, tt.password); got != tt.want || err != nil {
			t.Errorf("%q: got %t and error %v, want %t", tt.password, got, err, tt.want)
		}
	}
}

func TestPasswordErrors(t *testing.T) {
	if _, err := HashPassword(strings.Repeat("a", 73)); err == nil {
		t.Error("73 bytes: no error")
	}
	if ok, err := CheckPassword("not a hash", "secret"); ok || err == nil {
		t.Errorf("broken hash: got %t and error %v", ok, err)
	}
}
