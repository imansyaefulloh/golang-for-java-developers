package route

import (
	"slices"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestPlan(t *testing.T) {
	parcels := []Parcel{
		{"RSI3", "Solo", 100},
		{"RSI2", "Bandung", 200},
		{"RSI1", "Solo", 400},
	}
	before := slices.Clone(parcels)

	want := []Tour{
		{"Bandung", []string{"RSI2"}, 200},
		{"Solo", []string{"RSI3", "RSI1"}, 500},
	}
	if diff := cmp.Diff(want, Plan(parcels)); diff != "" {
		t.Errorf("wrong tours (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff(before, parcels); diff != "" {
		t.Errorf("Plan changed the parcels (-before +after):\n%s", diff)
	}
}

func TestPlanWithoutParcels(t *testing.T) {
	// An empty list and nil are both fine, so only the length counts.
	if got := Plan(nil); len(got) != 0 {
		t.Errorf("Plan(nil) = %v, want no tours", got)
	}
}
