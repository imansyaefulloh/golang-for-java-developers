package counter

import (
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

const day = 24 * time.Hour

// TestStory lets some weeks pass at the counter. Each step starts with the time
// since the step before.
func TestStory(t *testing.T) {
	now := time.Date(2027, 1, 4, 9, 0, 0, 0, time.UTC)
	service := New(func() time.Time { return now })
	for i, step := range []struct {
		wait    time.Duration
		request string
		status  int
		list    string // the shelf after the step
	}{
		{0, "DELETE /parcels/a", 404, "[]"},
		{0, "PUT /parcels/b", 204, `["b"]`},
		{day, "PUT /parcels/a", 204, `["b","a"]`},
		{day, "PUT /parcels/b", 409, `["b","a"]`},
		{5*day - 1, "DELETE /parcels/x", 404, `["b","a"]`},
		{1, "DELETE /parcels/b", 404, `["a"]`}, // It came seven days ago.
		{0, "PUT /parcels/b", 204, `["a","b"]`},
		{0, "DELETE /parcels/a", 204, `["b"]`},
		{0, "DELETE /parcels/a", 404, `["b"]`},
		{7 * day, "PUT /parcels/b", 204, `["b"]`}, // It comes again, just after its end.
		{0, "DELETE /parcels/b", 204, "[]"},
	} {
		now = now.Add(step.wait)
		method, path, _ := strings.Cut(step.request, " ")
		w := httptest.NewRecorder()
		service.ServeHTTP(w, httptest.NewRequest(method, path, nil))
		if w.Code != step.status {
			t.Errorf("step %d, %s: status %d, want %d", i+1, step.request, w.Code, step.status)
		}
		w = httptest.NewRecorder()
		service.ServeHTTP(w, httptest.NewRequest("GET", "/parcels", nil))
		if got := strings.TrimSpace(w.Body.String()); w.Code != 200 || got != step.list {
			t.Errorf("step %d, %s: the shelf is %s, want %s", i+1, step.request, got, step.list)
		}
	}
}
