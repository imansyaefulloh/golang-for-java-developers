package route

import (
	"maps"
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
	Grams   int
}

// Plan puts the parcels for the same city into one tour.
func Plan(parcels []Parcel) []Tour {
	byCity := map[string]Tour{}
	for _, p := range parcels {
		tour := byCity[p.City]
		tour.City = p.City
		tour.Numbers = append(tour.Numbers, p.Number)
		tour.Grams += p.Grams
		byCity[p.City] = tour
	}
	tours := []Tour{}
	for _, city := range slices.Sorted(maps.Keys(byCity)) {
		tours = append(tours, byCity[city])
	}
	return tours
}
