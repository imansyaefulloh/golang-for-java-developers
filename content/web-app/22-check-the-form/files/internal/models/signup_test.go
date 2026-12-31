package models

import (
	"maps"
	"slices"
	"strings"
	"testing"
)

func TestCheckSignUp(t *testing.T) {
	tests := []struct {
		name  string
		form  SignUp
		wrong []string
	}{
		{"all right", SignUp{"dewi@mail.example", "12345678"}, nil},
		{"empty", SignUp{}, []string{"email", "password"}},
		{"no address", SignUp{"dewi", "12345678"}, []string{"email"}},
		{"name and address", SignUp{"Dewi <dewi@mail.example>", "12345678"}, []string{"email"}},
		{"7 characters in 14 bytes", SignUp{"dewi@mail.example", "ééééééé"}, []string{"password"}},
		{"72 bytes", SignUp{"dewi@mail.example", strings.Repeat("a", 72)}, nil},
		{"74 bytes", SignUp{"dewi@mail.example", strings.Repeat("é", 37)}, []string{"password"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := slices.Sorted(maps.Keys(tt.form.Check()))
			if !slices.Equal(got, tt.wrong) {
				t.Errorf("wrong fields are %v, want %v", got, tt.wrong)
			}
		})
	}
}
