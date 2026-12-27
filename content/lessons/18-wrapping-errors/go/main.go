package main

import (
	"errors"
	"fmt"
)

// ErrUnknown means that the book has no such recipe.
var ErrUnknown = errors.New("unknown recipe")

// AmountError says which ingredient has a bad amount.
type AmountError struct {
	Ingredient, Amount string
}

func (e AmountError) Error() string {
	return "bad amount of " + e.Ingredient + ": " + e.Amount
}

func read(recipe string) error {
	switch recipe {
	case "soup":
		return nil
	case "bread":
		return AmountError{"flour", "lots"}
	}
	return ErrUnknown
}

func cook(recipe string) error {
	if err := read(recipe); err != nil {
		return fmt.Errorf("cook %s: %w", recipe, err)
	}
	return nil
}

func main() {
	recipes := []string{"soup", "bread", "pizza"}
	for _, recipe := range recipes {
		err := cook(recipe)
		if err == nil {
			fmt.Println(recipe, "is ready")
			continue
		}
		fmt.Println("Error:", err)
		if errors.Is(err, ErrUnknown) {
			fmt.Println("  Try another book")
		}
		if bad, ok := errors.AsType[AmountError](err); ok {
			fmt.Println("  Fix", bad.Ingredient)
		}
	}
}
