// Package courier talks to the computer of the courier.
package courier

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"example.com/resi/parcel"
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
	address, key string
	http         *http.Client
}

// New returns a client for the courier at an address, such as https://courier.example.
func New(address, key string, client *http.Client) *Client {
	return &Client{address: address, key: key, http: client}
}

// Track asks where a parcel is.
func (c *Client) Track(ctx context.Context, number string) (Parcel, error) {
	var p Parcel
	err := c.send(ctx, http.MethodGet, "/v1/parcels/"+url.PathEscape(number), nil, &p)
	return p, err
}

// Create announces a parcel, and returns the number that it gets.
// The number of the label doesn't matter.
func (c *Client) Create(ctx context.Context, l parcel.Label) (string, error) {
	type address struct {
		Name  string   `json:"name"`
		Lines []string `json:"lines"`
	}
	body := struct {
		From    address `json:"from"`
		To      address `json:"to"`
		Grams   int     `json:"grams"`
		Express bool    `json:"express"`
	}{address(l.From), address(l.To), l.Grams, l.Express}
	var created struct {
		Number string `json:"number"`
	}
	err := c.send(ctx, http.MethodPost, "/v1/parcels", body, &created)
	return created.Number, err
}

// send writes in as JSON, if there is any, and reads the answer into out.
func (c *Client) send(ctx context.Context, method, path string, in, out any) error {
	var body []byte
	if in != nil {
		var err error
		if body, err = json.Marshal(in); err != nil {
			return err
		}
	}
	request, err := http.NewRequestWithContext(ctx, method, c.address+path, bytes.NewReader(body))
	if err != nil {
		return err
	}
	request.Header.Set("Authorization", "Bearer "+c.key)
	if in != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	response, err := c.http.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode/100 != 2 {
		return fmt.Errorf("the courier answered %s", response.Status)
	}
	if err := json.NewDecoder(response.Body).Decode(out); err != nil {
		return fmt.Errorf("read the courier's answer: %w", err)
	}
	return nil
}
