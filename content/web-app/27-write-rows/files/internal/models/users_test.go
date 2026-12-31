package models

import "testing"

func TestAdd(t *testing.T) {
	users := Users{openTest(t)}
	tests := []struct {
		name, email string
		ok          bool
	}{
		{"new", "dewi@mail.example", true},
		{"the same again", "dewi@mail.example", false},
		{"capital letters", "Dewi@mail.example", false},
		{"an apostrophe", "o'brien@mail.example", true},
		{"SQL", "x'); delete from users; --", true},
	}
	want := 0
	for _, tt := range tests {
		err := users.Add(t.Context(), tt.email)
		if (err == nil) != tt.ok {
			t.Errorf("%s: error %v", tt.name, err)
		}
		if tt.ok {
			want++
		}
		if n, err := users.Count(t.Context()); n != want || err != nil {
			t.Errorf("%s: %d users and error %v, want %d", tt.name, n, err, want)
		}
	}
}
