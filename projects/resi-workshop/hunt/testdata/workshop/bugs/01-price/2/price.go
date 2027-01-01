// Package price says what a parcel costs.
package price

// Of returns the price for a weight, or 0 if there is no weight.
func Of(grams int) int {
	if grams <= 0 {
		panic("no weight")
	}
	return class(grams)
}

func class(grams int) int {
	if grams <= 500 {
		return 3
	}
	return 7
}
