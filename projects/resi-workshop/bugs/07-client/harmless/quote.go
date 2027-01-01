package quote

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strconv"
)

// Price asks for the price of a parcel in rupiah.
func Price(ctx context.Context, client *http.Client, address, key, city string, grams int) (int, error) {
	target, err := url.Parse(address)
	if err != nil {
		return 0, err
	}
	target.Path += "/quote"
	target.RawQuery = "grams=" + strconv.Itoa(grams) + "&to=" + url.QueryEscape(city)
	request := (&http.Request{Method: "GET", URL: target, Header: http.Header{"X-Key": {key}}}).WithContext(ctx)
	response, err := client.Do(request)
	if err != nil {
		return 0, err
	}
	defer response.Body.Close()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		return 0, err
	}
	var answer map[string]any
	if response.StatusCode != 200 || json.Unmarshal(body, &answer) != nil {
		return 0, errors.New("the server has no price")
	}
	price, ok := answer["price"].(float64)
	if !ok {
		return 0, errors.New("the server sent no price")
	}
	return int(price), nil
}
