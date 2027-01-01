package notice

// Tracker knows the status of parcels.
type Tracker interface {
	Status(number string) (string, error)
}

// Sender sends a text to a customer.
type Sender interface {
	Send(text string) error
}

// Tell sends the status of a parcel to its customer.
func Tell(t Tracker, s Sender, number string) error {
	status, err := t.Status(number)
	if err != nil {
		return err
	}
	return s.Send(number + ": " + status)
}
