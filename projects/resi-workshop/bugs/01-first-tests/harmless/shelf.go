package shelf

import (
	"fmt"
	"regexp"
	"strconv"
)

var end = regexp.MustCompile(`([0-9])([0-9])$`)

// Find returns the shelf and the place for a tracking number.
func Find(number string) (shelf, place int, err error) {
	match := end.FindStringSubmatch(number)
	if match == nil {
		return 0, 0, fmt.Errorf("no place for %q", number)
	}
	shelf, err = strconv.Atoi(match[1])
	if err != nil {
		return 0, 0, err
	}
	place, err = strconv.Atoi(match[2])
	return shelf, place, err
}
