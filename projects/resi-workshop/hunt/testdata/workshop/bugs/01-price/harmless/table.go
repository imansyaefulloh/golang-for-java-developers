package price

// Of returns the price for a weight, or 0 if there is no weight.
func Of(grams int) int {
	switch {
	case grams <= 0:
		return 0
	case grams <= 500:
		return 3
	default:
		return 7
	}
}
