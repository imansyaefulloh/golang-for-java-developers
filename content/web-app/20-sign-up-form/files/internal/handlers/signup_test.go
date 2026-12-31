package handlers

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

// post sends a form to the app, as a browser does.
func post(path string, form url.Values) *httptest.ResponseRecorder {
	r := httptest.NewRequest("POST", path, strings.NewReader(form.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	Routes().ServeHTTP(w, r)
	return w
}

func TestSignUp(t *testing.T) {
	w := post("/sign-up", url.Values{"email": {"dewi@mail.example"}, "password": {"correct horse"}})
	body := w.Body.String()
	if w.Code != http.StatusOK || !strings.Contains(body, "You signed up with dewi@mail.example.") {
		t.Errorf("got %d %q", w.Code, body)
	}
	if strings.Contains(body, "correct horse") {
		t.Error("the page shows the password")
	}
}

func TestSignUpIgnoresTheAddress(t *testing.T) {
	body := post("/sign-up?email=other@mail.example", url.Values{}).Body.String()
	if strings.Contains(body, "other@mail.example") {
		t.Error("the page uses the email from the address")
	}
}
