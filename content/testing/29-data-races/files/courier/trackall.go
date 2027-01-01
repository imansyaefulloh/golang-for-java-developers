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
// the others, together with an error.
func (c *Client) TrackAll(ctx context.Context, numbers []string) (map[string]Parcel, error) {
	var (
		group   sync.WaitGroup
		free    = make(chan struct{}, maxRequests)
		mu      sync.Mutex // for the two variables below
		parcels = map[string]Parcel{}
		errs    []error
	)
	for _, number := range numbers {
		free <- struct{}{}
		group.Go(func() {
			defer func() { <-free }()
			p, err := c.Track(ctx, number)
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				errs = append(errs, fmt.Errorf("%s: %w", number, err))
				return
			}
			parcels[number] = p
		})
	}
	group.Wait()
	return parcels, errors.Join(errs...)
}
