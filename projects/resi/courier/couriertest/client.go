package couriertest

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"example.com/resi/courier"
	"example.com/resi/parcel"
)

// NewClient returns a real client whose requests go to c. Everything between
// them, such as JSON and attempts after an error, is as in production.
func NewClient(t testing.TB, c *Courier) *courier.Client {
	t.Helper()
	server := httptest.NewTestServer(t, Handler(c))
	return courier.New("https://courier.example", "test-key", server.Client())
}

// Handler answers requests like the computer of the courier. It is for tests of
// programs that only take an address, and it accepts every key.
func Handler(c *Courier) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/parcels/{number}", func(w http.ResponseWriter, r *http.Request) {
		p, err := c.Track(r.Context(), r.PathValue("number"))
		answer(w, http.StatusOK, p, err)
	})
	mux.HandleFunc("POST /v1/parcels", func(w http.ResponseWriter, r *http.Request) {
		var l parcel.Label // JSON ignores the case of names, so "from" fits From.
		if err := json.NewDecoder(r.Body).Decode(&l); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		number, err := c.Create(r.Context(), l)
		answer(w, http.StatusCreated, map[string]string{"number": number}, err)
	})
	return mux
}

// answer writes a value, or the status that belongs to an error.
func answer(w http.ResponseWriter, status int, value any, err error) {
	invalid, isInvalid := errors.AsType[*courier.InvalidError](err)
	switch {
	case err == nil:
	case isInvalid:
		status, value = http.StatusUnprocessableEntity, map[string]any{"fields": invalid.Fields}
	case errors.Is(err, courier.ErrNotFound):
		status = http.StatusNotFound
	case errors.Is(err, courier.ErrKey):
		status = http.StatusUnauthorized
	case errors.Is(err, courier.ErrBusy):
		status = http.StatusTooManyRequests
	case errors.Is(err, courier.ErrUnavailable):
		status = http.StatusServiceUnavailable
	default:
		status = http.StatusInternalServerError
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(value) // An error here reaches the client as a broken answer.
}
