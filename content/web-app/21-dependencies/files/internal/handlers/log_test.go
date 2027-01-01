package handlers

import (
	"bytes"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5/middleware"
)

func TestLogHasTheStatus(t *testing.T) {
	silent := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {})
	broken := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { panic("oh no") })
	tests := []struct {
		path    string
		handler http.Handler
		want    string
	}{
		{"/galleries/1", newApp().Routes(), `GET "/galleries/1" 200 `},
		{"/nope", newApp().Routes(), `GET "/nope" 404 `},
		{"/silent", logRequests(silent), `GET "/silent" 200 `},
		{"/broken", logRequests(middleware.Recoverer(broken)), `GET "/broken" 500 `},
	}
	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			var out bytes.Buffer
			log.SetOutput(&out)
			t.Cleanup(func() { log.SetOutput(os.Stderr) })
			tt.handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", tt.path, nil))
			if !strings.Contains(out.String(), tt.want) {
				t.Errorf("log is %q, want %q in it", out.String(), tt.want)
			}
		})
	}
}

func TestLogHidesNoFeatures(t *testing.T) {
	flush := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := http.NewResponseController(w).Flush(); err != nil {
			t.Error(err)
		}
	})
	w := httptest.NewRecorder()
	logRequests(flush).ServeHTTP(w, httptest.NewRequest("GET", "/", nil))
	if !w.Flushed {
		t.Error("Flush didn't reach the original writer")
	}
}
