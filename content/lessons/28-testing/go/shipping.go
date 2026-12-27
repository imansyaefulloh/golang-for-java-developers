package shipping

import "errors"

// Cost returns the price for sending a parcel.
func Cost(grams int) (int, error) {
	switch {
	case grams <= 0:
		return 0, errors.New("a parcel must weigh something")
	case grams <= 500:
		return 3, nil
	case grams <= 2000:
		return 7, nil
	}
	return 12, nil
}
