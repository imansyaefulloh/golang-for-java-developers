package parcel

import (
	"errors"
	"fmt"
)

// The problems that Check finds, besides ErrIncomplete.
var (
	ErrNumber = errors.New("wrong tracking number")
	ErrWeight = errors.New("the weight must be between 1 g and 30 kg")
)

// Check returns all problems of a label, or nil if it can be printed.
func (l Label) Check() error {
	var problems []error
	if _, err := Parse(l.Number); err != nil {
		problems = append(problems, fmt.Errorf("%w: %w", ErrNumber, err))
	}
	if l.Grams < 1 || l.Grams > 30_000 {
		problems = append(problems, ErrWeight)
	}
	if !l.From.complete() {
		problems = append(problems, fmt.Errorf("sender: %w", ErrIncomplete))
	}
	if !l.To.complete() {
		problems = append(problems, fmt.Errorf("recipient: %w", ErrIncomplete))
	}
	return errors.Join(problems...)
}

func (a Address) complete() bool { return a.Name != "" && len(a.Lines) > 0 }
