package courier

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"slices"
	"strings"
)

// What can go wrong at the courier, besides InvalidError.
var (
	ErrKey         = errors.New("the courier refused the key")
	ErrNotFound    = errors.New("the courier doesn't know this parcel")
	ErrBusy        = errors.New("too many requests for the courier")
	ErrUnavailable = errors.New("the courier is out of service")
)

// InvalidError means that the courier refused a parcel.
type InvalidError struct {
	Fields map[string]string // what is wrong with each field, such as "grams"
}

func (e *InvalidError) Error() string {
	fields := slices.Sorted(maps.Keys(e.Fields))
	return "the courier refused the parcel: " + strings.Join(fields, ", ")
}

// answerError returns the error for an answer without success.
func answerError(response *http.Response) error {
	switch response.StatusCode {
	case http.StatusUnauthorized:
		return ErrKey
	case http.StatusNotFound:
		return ErrNotFound
	case http.StatusTooManyRequests:
		return ErrBusy
	case http.StatusServiceUnavailable:
		return ErrUnavailable
	case http.StatusUnprocessableEntity:
		var invalid InvalidError
		if err := json.NewDecoder(response.Body).Decode(&invalid); err != nil {
			return fmt.Errorf("read the wrong fields: %w", err)
		}
		return &invalid
	}
	return fmt.Errorf("the courier answered %s", response.Status)
}
