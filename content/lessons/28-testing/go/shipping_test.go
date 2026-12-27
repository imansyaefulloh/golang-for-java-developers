package shipping

import "testing"

func TestCost(t *testing.T) {
	tests := []struct {
		name  string
		grams int
		want  int
	}{
		{"light", 120, 3},
		{"just light", 500, 3},
		{"medium", 501, 7},
		{"heavy", 2500, 12},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := Cost(test.grams)
			if err != nil {
				t.Fatal("unexpected error:", err)
			}
			if got != test.want {
				t.Errorf("Cost(%d) = %d, want %d",
					test.grams, got, test.want)
			}
		})
	}
}

func TestCostWithoutWeight(t *testing.T) {
	_, err := Cost(0)
	if err == nil {
		t.Error("Cost(0) should return an error")
	}
}
