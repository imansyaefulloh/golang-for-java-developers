package main

import (
	"context"
	"errors"
	"net/http"
	"regexp"
	"strings"
	"testing"

	"example.com/resi/courier/couriertest"
	"example.com/resi/parcel"
)

// brokenStore can't save anything. It has no other methods, so a test that
// needs one of them panics.
type brokenStore struct {
	storage
}

func (brokenStore) Add(context.Context, shipment) error {
	return errors.New("the disk is full")
}

func TestParcelThatIsNotSaved(t *testing.T) {
	t.Parallel()
	c := couriertest.New()
	w := newAppWith(brokenStore{}, c).visit("POST", "/parcels", form)
	if w.Code != http.StatusInternalServerError {
		t.Errorf("status %d, want %d", w.Code, http.StatusInternalServerError)
	}
	// The courier has the parcel, so somebody must write down its number.
	number := regexp.MustCompile(`RSI\d+`).FindString(w.Body.String())
	if _, err := c.Track(t.Context(), number); err != nil {
		t.Errorf("the page doesn't say the number: %v\n%s", err, w.Body)
	}
	if strings.Contains(w.Body.String(), "disk") {
		t.Errorf("the page shows the error of the database:\n%s", w.Body)
	}
}

// patientStore fails if nobody waits for it any more, as a database does.
type patientStore struct {
	storage
	added bool
}

func (s *patientStore) Add(ctx context.Context, _ shipment) error {
	s.added = ctx.Err() == nil
	return ctx.Err()
}

func TestVisitorLeavesEarly(t *testing.T) {
	t.Parallel()
	s := &patientStore{}
	ctx, leave := context.WithCancel(t.Context())
	a := newAppWith(s, answerThen{couriertest.New(), leave})

	a.visitWith(ctx, "POST", "/parcels", form)
	if !s.added {
		t.Error("the courier has the parcel, but the shop didn't save it")
	}
}

// answerThen is a courier that calls a function before it answers.
type answerThen struct {
	*couriertest.Courier
	then func()
}

func (c answerThen) Create(ctx context.Context, l parcel.Label) (string, error) {
	number, err := c.Courier.Create(ctx, l)
	c.then()
	if ctx.Err() != nil { // A real client gives up in this case.
		return "", ctx.Err()
	}
	return number, err
}
