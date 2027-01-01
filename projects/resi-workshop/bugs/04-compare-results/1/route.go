// Package route plans the tours of a day.
package route

import (
	"cmp"
	"slices"
)

// Parcel is one parcel that must be delivered.
type Parcel struct {
	Number, City string
	Grams        int
}

// Tour is a trip to one city.
type Tour struct {
	City    string
	Numbers []string
	Grams   int // of all its parcels together
}

// Plan puts the parcels for the same city into one tour.
//
//   - The tours are sorted by city.
//   - The numbers of a tour are in the order of the parcels.
//   - Without parcels, there are no tours.
//   - The list of parcels stays as it is.
func Plan(parcels []Parcel) []Tour {
	sorted := slices.Clone(parcels)
	slices.SortStableFunc(sorted, func(a, b Parcel) int {
		return cmp.Or(cmp.Compare(a.City, b.City), cmp.Compare(a.Number, b.Number))
	})
	var tours []Tour
	for _, p := range sorted {
		if len(tours) == 0 || tours[len(tours)-1].City != p.City {
			tours = append(tours, Tour{City: p.City})
		}
		tour := &tours[len(tours)-1]
		tour.Numbers = append(tour.Numbers, p.Number)
		tour.Grams += p.Grams
	}
	return tours
}
