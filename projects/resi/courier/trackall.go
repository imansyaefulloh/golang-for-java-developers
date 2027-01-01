package courier

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

// maxRequests is how many requests TrackAll sends at the same time.
const maxRequests = 4

// TrackAll asks for several parcels at once. If some of them fail, it returns
// the others, together with an error for each in the order of the numbers.
func (c *Client) TrackAll(ctx context.Context, numbers []string) (map[string]Parcel, error) {
	var (
		group   sync.WaitGroup
		free    = make(chan struct{}, maxRequests)
		errs    = make([]error, len(numbers)) // Each goroutine has its own place.
		mu      sync.Mutex                    // for parcels
		parcels = map[string]Parcel{}
	)
	for i, number := range numbers {
		free <- struct{}{}
		group.Go(func() {
			defer func() { <-free }()
			p, err := c.Track(ctx, number)
			if err != nil {
				errs[i] = fmt.Errorf("%s: %w", number, err)
				return
			}
			mu.Lock()
			defer mu.Unlock()
			parcels[number] = p
		})
	}
	group.Wait()
	return parcels, errors.Join(errs...)
}
