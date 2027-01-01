package remind

import (
	"errors"
	"slices"
)

// Order is a parcel that must be paid.
type Order struct {
	Number, Phone  string
	Paid, Reminded bool
}

// Store keeps the orders.
type Store interface {
	Orders() ([]Order, error)
	MarkReminded(number string) error
}

// Sender sends a text to a phone.
type Sender interface {
	Send(phone, text string) error
}

// All sends one message for each order that is neither paid nor reminded.
func All(store Store, sender Sender) error {
	orders, err := store.Orders()
	if err != nil {
		return err
	}
	open := slices.DeleteFunc(slices.Clone(orders), func(o Order) bool { return o.Paid || o.Reminded })
	var problems error
	for _, o := range slices.Backward(open) {
		err := sender.Send(o.Phone, o.Number+" is waiting for your money.")
		if err == nil {
			err = store.MarkReminded(o.Number)
		}
		problems = errors.Join(problems, err)
	}
	return problems
}
