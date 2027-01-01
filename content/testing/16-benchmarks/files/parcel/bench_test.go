package parcel_test

import (
	"testing"

	"example.com/resi/parcel"
)

func BenchmarkParse(b *testing.B) {
	for name, text := range map[string]string{
		"clean": "RSI123456782",
		"typed": "rsi 1234 5678 2",
	} {
		b.Run(name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if _, err := parcel.Parse(text); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func BenchmarkLabelText(b *testing.B) {
	label := newLabel()
	b.ReportAllocs()
	for b.Loop() {
		label.Text()
	}
}

// Scanners send only clean numbers, so this case must stay cheap.
func TestParseCleanNumberNeedsNoMemory(t *testing.T) {
	allocations := testing.AllocsPerRun(100, func() {
		if _, err := parcel.Parse("RSI123456782"); err != nil {
			t.Fatal(err)
		}
	})
	if allocations != 0 {
		t.Errorf("Parse allocates %v times for a clean number, want 0", allocations)
	}
}
