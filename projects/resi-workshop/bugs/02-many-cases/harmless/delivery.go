package delivery

import "fmt"

var classes = []struct{ upTo, days, express int }{
	{50, 1, 1},
	{500, 2, 1},
}

// Days returns how many days a parcel needs.
func Days(km int, express bool) (int, error) {
	if km < 0 {
		return 0, fmt.Errorf("%d km is not a distance", km)
	}
	for _, class := range classes {
		if km > class.upTo {
			continue
		}
		if express {
			return class.express, nil
		}
		return class.days, nil
	}
	if express {
		return 2, nil
	}
	return 4, nil
}
