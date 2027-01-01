// Package quote asks a courier what a parcel costs.
package quote

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
)

// Price asks for the price of a parcel in rupiah.
//
// It sends GET /quote to the server at address, such as https://quotes.example,
// with the parameters "to" for the city and "grams" for the weight. The header
// X-Key contains the key. The answer is JSON, such as {"price": 18000}.
//
//   - Every status but 200 is an error.
//   - An answer without a price is an error. A price of 0 isn't, because
//     some parcels are free.
func Price(ctx context.Context, client *http.Client, address, key, city string, grams int) (int, error) {
	query := url.Values{"to": {city}, "grams": {strconv.Itoa(grams)}}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, address+"/quote?"+query.Encode(), nil)
	if err != nil {
		return 0, err
	}
	request.Header.Set("X-Key", key)
	response, err := client.Do(request)
	if err != nil {
		return 0, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("no price: %s", response.Status)
	}
	var answer struct{ Price *int }
	if err := json.NewDecoder(response.Body).Decode(&answer); err != nil {
		return 0, fmt.Errorf("no price: %w", err)
	}
	if answer.Price == nil {
		return 0, fmt.Errorf("no price in the answer")
	}
	return *answer.Price, nil
}
