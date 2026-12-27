package main

import (
	"cmp"
	"fmt"
)

// largest works for all types that have an order.
func largest[T cmp.Ordered](first T, others ...T) T {
	best := first
	for _, other := range others {
		if other > best {
			best = other
		}
	}
	return best
}

// Stack holds values of one type.
type Stack[T any] struct {
	items []T
}

func (s *Stack[T]) Push(item T) {
	s.items = append(s.items, item)
}

// Pop returns the newest value, or false if there is none.
func (s *Stack[T]) Pop() (T, bool) {
	if len(s.items) == 0 {
		var zero T
		return zero, false
	}
	last := len(s.items) - 1
	item := s.items[last]
	s.items = s.items[:last]
	return item, true
}

func main() {
	fmt.Println("Largest number:", largest(17, 42, 8))
	fmt.Println("Last one:", largest("mango", "plum", "kiwi"))

	var plates Stack[string]
	plates.Push("blue")
	plates.Push("red")
	for {
		plate, ok := plates.Pop()
		if !ok {
			break
		}
		fmt.Println("Washing", plate)
	}
}
