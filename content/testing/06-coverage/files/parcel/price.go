package parcel

// Price returns what a parcel costs: 5 for each kilogram
// that was started. The weight must be above 0.
func Price(grams int) int {
	return (grams + 999) / 1000 * 5
}
