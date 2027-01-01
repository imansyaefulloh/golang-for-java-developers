// Package courier talks to the computer of the courier.
package courier

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

// Parcel is what the courier knows about a parcel.
type Parcel struct {
	Number string  `json:"number"`
	Status string  `json:"status"`
	Events []Event `json:"events"` // the oldest first
}

// Event is a step on the way of a parcel.
type Event struct {
	At     time.Time `json:"at"`
	Place  string    `json:"place"`
	Status string    `json:"status"`
}

// Client sends requests to the courier.
type Client struct {
	address string
	http    *http.Client
}

// New returns a client for the courier at an address, such as https://courier.example.
func New(address string, client *http.Client) *Client {
	return &Client{address: address, http: client}
}

// Track asks where a parcel is.
func (c *Client) Track(ctx context.Context, number string) (Parcel, error) {
	address := c.address + "/v1/parcels/" + url.PathEscape(number)
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return Parcel{}, err
	}
	response, err := c.http.Do(request)
	if err != nil {
		return Parcel{}, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return Parcel{}, fmt.Errorf("the courier answered %s", response.Status)
	}
	var p Parcel
	if err := json.NewDecoder(response.Body).Decode(&p); err != nil {
		return Parcel{}, fmt.Errorf("read the courier's answer: %w", err)
	}
	return p, nil
}
