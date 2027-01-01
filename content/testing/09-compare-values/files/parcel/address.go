package parcel

import (
	"errors"
	"fmt"
	"strings"
)

// Address is where a parcel comes from or goes to.
type Address struct {
	Name  string
	Lines []string // such as the street and the city
}

// ErrIncomplete means that an address is too short.
var ErrIncomplete = errors.New("incomplete address")

// ReadAddress reads an address from a text. The first line
// is the name. Empty lines and outer spaces don't count.
func ReadAddress(text string) (Address, error) {
	var lines []string
	for line := range strings.Lines(text) {
		line = strings.TrimSpace(line)
		if line != "" {
			lines = append(lines, line)
		}
	}
	if len(lines) < 2 {
		return Address{}, fmt.Errorf(
			"%w: a name and a line are needed", ErrIncomplete)
	}
	return Address{Name: lines[0], Lines: lines[1:]}, nil
}
