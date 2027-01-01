// Package remind asks customers to pay for their parcels.
package remind

import (
	"errors"
	"fmt"
)

// Order is a parcel that must be paid.
type Order struct {
	Number, Phone  string
	Paid, Reminded bool
}

// Store keeps the orders.
type Store interface {
	Orders() ([]Order, error)
	// MarkReminded remembers that a customer got a message.
	MarkReminded(number string) error
}

// Sender sends a text to a phone.
type Sender interface {
	Send(phone, text string) error
}

// All sends one message for each order that is neither paid nor reminded, and
// marks the order.
//
//   - An order is marked only after its message was sent.
//   - If something fails for one order, the others still get their messages.
//     At the end, All returns an error that contains the errors of all orders.
//   - The text contains the number of the order. The rest of it, and the order
//     of the messages, aren't promised.
func All(store Store, sender Sender) error {
	orders, err := store.Orders()
	if err != nil {
		return err
	}
	var errs []error
	for _, o := range orders {
		if o.Paid || o.Reminded {
			continue
		}
		if err := sender.Send(o.Phone, "Please pay for "+o.Number); err != nil {
			errs = append(errs, fmt.Errorf("order %s: %w", o.Number, err))
			continue
		}
		if err := store.MarkReminded(o.Number); err != nil {
			errs = append(errs, fmt.Errorf("order %s: %w", o.Number, err))
		}
	}
	return errors.Join(errs...)
}
